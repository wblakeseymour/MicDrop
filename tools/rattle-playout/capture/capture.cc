// SPDX-License-Identifier: MPL-2.0
// Exercise the real CaptureHub, AudioDevice and WebRTC resampler. Only the
// platform capture endpoint and the recording consumer are simulated.
#include "audio_device.h"
#include "api/make_ref_counted.h"

#include <algorithm>
#include <array>
#include <atomic>
#include <chrono>
#include <cstdio>
#include <cstdlib>
#include <cstring>
#include <new>
#include <thread>

static thread_local bool measuring = false;
static std::atomic<unsigned long> allocations{0};
void* operator new(std::size_t size) {
  if (measuring) ++allocations;
  if (auto* p = std::malloc(size ? size : 1)) return p;
  throw std::bad_alloc();
}
void* operator new[](std::size_t size) { return ::operator new(size); }
void operator delete(void* p) noexcept { std::free(p); }
void operator delete[](void* p) noexcept { std::free(p); }
void operator delete(void* p, std::size_t) noexcept { std::free(p); }
void operator delete[](void* p, std::size_t) noexcept { std::free(p); }

enum Action { Join, Undeafen, Toggle, Repeat, Continuous, Discontinuity, TimestampError };
static Action action;
static int rate, prefix;
static bool tone;
static std::atomic<int> phase{0};
static void require(bool ok) {
  if (!ok) {
    std::fprintf(stderr, "Failed at rate %d prefix %d action %d tone %d phase %d\n",
                 rate, prefix, int(action), int(tone), phase.load());
    std::abort();
  }
}
template <class F> void wait_until(F ready) {
  const auto deadline = std::chrono::steady_clock::now() + std::chrono::seconds(5);
  while (!ready()) {
    require(std::chrono::steady_clock::now() < deadline);
    std::this_thread::yield();
  }
}

struct Receiver final : webrtc::AudioTransport {
  using Block = std::array<int16_t, 960>;
  std::array<Block, 4> pcm{};
  size_t count = 0;
  int32_t RecordedDataIsAvailable(const void* data, size_t frames, size_t bytes, size_t channels,
                                 uint32_t hz, uint32_t, int32_t, uint32_t, bool, uint32_t&) override {
    require(frames == 480 && bytes == 4 && channels == 2 && hz == 48000 && count < pcm.size());
    std::copy_n(static_cast<const int16_t*>(data), 960, pcm[count++].begin());
    return 0;
  }
  void PullRenderData(int, int, size_t, size_t, void*, int64_t*, int64_t*) override { std::abort(); }
  int32_t NeedMorePlayData(size_t, size_t, size_t, uint32_t, void*, size_t&, int64_t*, int64_t*) override {
    std::abort();
  }
  int nonzero(size_t block) const {
    require(block < count);
    int result = 0;
    for (int i = 0; i < 960; i += 2) result += (pcm[block][i] || pcm[block][i+1]);
    return result;
  }
  void write_pcm() const {
    require(std::fwrite(pcm.data(), sizeof(Block), count, stdout) == count);
  }
};

struct mdw_cancel { std::atomic<bool> stop{false}; };
extern "C" mdw_cancel* mdw_cancel_create() { return new mdw_cancel; }
extern "C" void mdw_cancel_request(mdw_cancel* c) { if (c) c->stop.store(true); }
extern "C" void mdw_cancel_free(mdw_cancel* c) { delete c; }
extern "C" int mdw_bridge_live(const char*, mdw_cancel*, void*, mdw_bridge_pull, mdw_bridge_gate,
                                mdw_bridge_applied, mdw_bridge_status, mdw_error*) { std::abort(); }

extern "C" int mdw_capture_live(const char*, mdw_cancel* cancel, void* ctx, mdw_format_sink format,
                                 mdw_packet_sink packet, mdw_error*) {
  mdw_report f{};
  f.sample_rate = rate;
  f.channels = 2;
  f.channel_mask = 3;
  const int frames = rate / 100;
  require(format(ctx, &f) == 0);
  std::array<float, 7680> input;
  auto send = [&](int n, float value, unsigned flags = 0) {
    if (!n) return;
    input.fill(value);
    measuring = true;
    require(packet(ctx, input.data(), n, flags) == 0);
    measuring = false;
  };
  phase = 1;
  wait_until([] { return phase == 2; });
  send(frames, 0.5f);
  send(prefix, 0.5f);
  phase = 3;
  wait_until([] { return phase == 4; });
  if (action >= Continuous) {
    send(frames, 0, action == Discontinuity ? 1 : action == TimestampError ? 4 : 0);
    send(frames, 0);
  } else {
    send(frames - prefix, tone ? -0.25f : 0);
    send(frames, tone ? -0.25f : 0);
    send(frames, -0.25f);
  }
  phase = 5;
  wait_until([&] { return cancel->stop.load(); });
  return 2;
}

static auto start(Receiver& sink, bool deafened) {
  auto d = webrtc::make_ref_counted<micdrop::AudioDevice>(0, "shared");
  d->SetDesktopMuted(deafened);
  require(d->Init() == 0 && d->RegisterAudioCallback(&sink) == 0);
  d->Authorize();
  require(d->StartRecording() == 0);
  return d;
}

// Return whether any old audio reached an expected silent interval. Write
// uninterrupted controls as binary PCM for a streaming byte comparison.
static bool trial(bool patched) {
  Receiver a, b;
  phase = 0;
  auto first = start(a, false);
  wait_until([] { return phase == 1; });
  decltype(first) second;
  if (action > Join && action < Continuous) second = start(b, action == Undeafen);
  phase = 2;
  wait_until([] { return phase == 3; });
  if (action == Join) {
    second = start(b, false);
  } else if (second) {
    if (action == Toggle) second->SetDesktopMuted(true);
    second->SetDesktopMuted(false);
    second->SetDesktopMuted(false);  // No change, no renewed hold.
  }
  phase = 4;
  wait_until([] { return phase == 5; });
  if (second) require(second->StopRecording() == 0);
  require(first->StopRecording() == 0);
  require(allocations == 0 && a.nonzero(0));
  if (action >= Continuous) {
    require(a.count == 3 && !a.nonzero(2));
    if (action != Discontinuity) a.write_pcm();
    return action == Discontinuity && a.nonzero(1);
  }
  require(a.count == 4 && b.count == (action == Join ? 3u : 4u));
  require(a.nonzero(3) && b.pcm[b.count-1] == a.pcm[3]);
  a.write_pcm();
  if (action == Repeat) {
    require(a.pcm == b.pcm);
    return false;
  }
  if (action == Undeafen) require(!b.nonzero(0));
  if (patched) {
    const size_t hold = (prefix != 0) + (rate != 48000);
    for (size_t i = 0; i < 3; ++i) {
      const auto block = b.count-3+i;
      if (i < hold) require(!b.nonzero(block));
      else require(b.pcm[block] == a.pcm[i+1]);
    }
  }
  return !tone && (b.nonzero(b.count-3) || b.nonzero(b.count-2));
}

int main(int argc, char** argv) {
  if (argc != 3) return 2;
  const bool gaps = std::strcmp(argv[1], "gaps") == 0;
  const bool patched = std::strcmp(argv[2], "patched") == 0;
  int cases = 0, silent = 0, stale = 0;
  for (rate = 8000; rate <= 384000; rate += 100) {
    if (gaps) {
      for (Action a : {Continuous, Discontinuity, TimestampError}) {
        action = a;
        prefix = a == Discontinuity ? rate/200 : 0;
        ++cases;
        silent += a == Discontinuity;
        stale += trial(patched);
      }
      continue;
    }
    for (int split : {0, 1, rate/200, rate/100-1}) {
      prefix = split;
      for (Action a : {Join, Undeafen, Toggle, Repeat}) {
        action = a;
        for (bool signal : {false, true}) {
          tone = signal;
          ++cases;
          silent += a != Repeat && !signal;
          stale += trial(patched);
        }
      }
    }
  }
  require(std::fflush(stdout) == 0);
  std::fprintf(stderr, "%s %s cases=%d expected_silent=%d stale=%d observed_new=%lu\n",
               argv[1], argv[2], cases, silent, stale, allocations.load());
  return stale == (patched ? 0 : gaps ? 3760 : 45129) ? 0 : 1;
}
