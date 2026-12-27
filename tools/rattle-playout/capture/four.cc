// SPDX-License-Identifier: MPL-2.0
// Drive four real recording devices on a shared synthetic endpoint. Compare
// each 10 ms delivery against an independent schedule read from stdin.
#include "audio_device.h"
#include "api/make_ref_counted.h"
#include <algorithm>
#include <array>
#include <atomic>
#include <chrono>
#include <cstdio>
#include <cstdlib>
#include <cstring>
#include <thread>

struct Step {
  unsigned rate, index, who, target, frames, flags, active, blocks, mask;
};
static Step step{};
static std::atomic<bool> ready{false};
static std::atomic<unsigned> requested{0}, completed{0};
static void check(bool ok) {
  if (!ok) {
    std::fprintf(stderr, "Driver error at %u Hz step %u\n", step.rate, step.index);
    std::abort();
  }
}
template<class F> static void wait_until(F ok) {
  const auto deadline = std::chrono::steady_clock::now() + std::chrono::seconds(5);
  while (!ok()) {
    check(std::chrono::steady_clock::now() < deadline);
    std::this_thread::yield();
  }
}

struct Sink final : webrtc::AudioTransport {
  using Block = std::array<int16_t, 960>;
  std::array<Block, 3> pcm{};
  unsigned count = 0;
  int32_t RecordedDataIsAvailable(const void* data, size_t frames, size_t bytes, size_t channels,
      uint32_t hz, uint32_t, int32_t, uint32_t, bool, uint32_t&) override {
    check(frames == 480 && bytes == 4 && channels == 2 && hz == 48000 && count < pcm.size());
    std::copy_n(static_cast<const int16_t*>(data), 960, pcm[count++].begin());
    return 0;
  }
  void PullRenderData(int, int, size_t, size_t, void*, int64_t*, int64_t*) override { std::abort(); }
  int32_t NeedMorePlayData(size_t, size_t, size_t, uint32_t, void*, size_t&, int64_t*, int64_t*) override {
    std::abort();
  }
};

struct mdw_cancel { std::atomic<bool> stop{false}; };
extern "C" mdw_cancel* mdw_cancel_create() { return new mdw_cancel; }
extern "C" void mdw_cancel_request(mdw_cancel* c) { if (c) c->stop = true; }
extern "C" void mdw_cancel_free(mdw_cancel* c) { delete c; }
extern "C" int mdw_bridge_live(const char*, mdw_cancel*, void*, mdw_bridge_pull, mdw_bridge_gate,
                                mdw_bridge_applied, mdw_bridge_status, mdw_error*) { std::abort(); }

extern "C" int mdw_capture_live(const char*, mdw_cancel* cancel, void* ctx, mdw_format_sink format,
                                 mdw_packet_sink packet, mdw_error*) {
  mdw_report f{};
  f.sample_rate = step.rate;
  f.channels = 2;
  f.channel_mask = 3;
  check(format(ctx, &f) == 0);
  std::array<float, 3840 * 3 * 2> input{};
  ready = true;
  unsigned last = 0;
  for (;;) {
    wait_until([&] { return cancel->stop || requested != last; });
    if (cancel->stop) return 2;
    last = requested;
    check(step.frames <= input.size() / 2);
    const float value = (1 + step.index % 16) / 32.0f;
    for (unsigned i = 0; i < step.frames; ++i) {
      input[2*i] = value;
      input[2*i+1] = -value;
    }
    check(packet(ctx, input.data(), step.frames, step.flags) == 0);
    completed = last;
  }
}

int main(int argc, char** argv) {
  const bool baseline = argc == 2 && std::strcmp(argv[1], "baseline") == 0;
  using Device = webrtc::scoped_refptr<micdrop::AudioDevice>;
  std::array<Device, 4> devices;
  std::array<Sink, 4> sinks{};
  auto start = [&](unsigned i, bool deaf) {
    devices[i] = webrtc::make_ref_counted<micdrop::AudioDevice>(0, "shared");
    devices[i]->SetDesktopMuted(deaf);
    check(devices[i]->Init() == 0 && devices[i]->RegisterAudioCallback(&sinks[i]) == 0);
    devices[i]->Authorize();
    check(devices[i]->StartRecording() == 0);
  };
  auto stop = [&](unsigned i) {
    if (!devices[i]) return;
    check(devices[i]->StopRecording() == 0);
    devices[i] = nullptr;
  };
  const Sink::Block silence{};
  unsigned steps = 0, deliveries = 0, gaps = 0, silent = 0, unexpected = 0, missing = 0;
  unsigned joins = 0, stops = 0, resumes = 0, four = 0;
  for (unsigned run = 0; run < 15; ++run) {
    for (unsigned index = 0; index < 4096; ++index) {
      check(std::scanf("%u %u %u %u %u %u %u %u %u", &step.rate, &step.index, &step.who,
                       &step.target, &step.frames, &step.flags, &step.active, &step.blocks, &step.mask) == 9);
      check(step.index == index && step.who >= 1 && step.who <= 3 && step.target <= 2 && step.blocks <= 3);
      if (index == 0) {
        requested = completed = 0;
        ready = false;
        start(0, false);
        wait_until([] { return ready.load(); });
      }
      unsigned i = step.who;
      if (!step.target) {
        if (devices[i]) ++stops;
        stop(i);
      } else if (!devices[i]) {
        ++joins;
        start(i, step.target == 1);
      } else {
        if (devices[i]->DesktopMuted() && step.target == 2) ++resumes;
        devices[i]->SetDesktopMuted(step.target == 1);
      }
      for (auto& s : sinks) s.count = 0;
      ++steps;
      gaps += step.flags == 1;
      four += step.active == 15;
      requested = index + 1;
      wait_until([&] { return completed == index + 1; });
      for (unsigned k = 0; k < 4; ++k) {
        const bool active = (step.active >> k) & 1;
        check(active == bool(devices[k]) && sinks[k].count == (active ? step.blocks : 0u));
        for (unsigned b = 0; b < sinks[k].count; ++b) {
          ++deliveries;
          const auto& reference = sinks[0].pcm[b];
          check(reference != silence);
          const bool audible = (step.mask >> (4*b + k)) & 1;
          if (!audible) ++silent;
          const auto& actual = sinks[k].pcm[b];
          if (actual != (audible ? reference : silence)) {
            if (unexpected + missing < 3)
              std::fprintf(stderr, "%u Hz step %u phone %u block %u expected %s\n",
                           step.rate, index, k, b, audible ? "audio" : "silence");
            if (audible) ++missing;
            else ++unexpected;
          }
        }
      }
    }
    for (unsigned k = 4; k > 0; --k) stop(k - 1);
  }
  unsigned extra;
  check(std::scanf("%u", &extra) == EOF && !std::ferror(stdin));
  std::printf("steps=%u all_four=%u joins=%u stops=%u undeafens=%u gaps=%u\n", steps, four, joins,
              stops, resumes, gaps);
  std::printf("deliveries=%u expected_silent=%u unexpected_audio=%u missing_or_changed_audio=%u\n",
              deliveries, silent, unexpected, missing);
  return missing == 0 && (baseline ? unexpected > 0 : unexpected == 0) ? 0 : 1;
}
