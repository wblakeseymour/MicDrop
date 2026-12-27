// SPDX-License-Identifier: MPL-2.0
// Continuous synthetic recording with concurrent controller threads.
#include "audio_device.h"
#include "api/make_ref_counted.h"
#include <algorithm>
#include <array>
#include <atomic>
#include <chrono>
#include <cstdio>
#include <cstdlib>
#include <thread>

static unsigned sample_rate;  // Fixed from the first start to the last stop.
static void check(bool ok) {
  if (!ok) {
    std::fprintf(stderr, "Driver error at %u Hz\n", sample_rate);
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
  std::atomic<unsigned> count{0}, heard{0}, last_heard{0};
  int32_t RecordedDataIsAvailable(const void* data, size_t frames, size_t bytes, size_t channels,
      uint32_t hz, uint32_t, int32_t, uint32_t, bool, uint32_t&) override {
    check(frames == 480 && bytes == 4 && channels == 2 && hz == 48000);
    const auto* p = static_cast<const int16_t*>(data);
    if (std::any_of(p, p + 960, [](int16_t x) { return x != 0; })) {
      ++heard;
      last_heard = count + 1;
    }
    ++count;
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
  f.sample_rate = sample_rate;
  f.channels = 2;
  f.channel_mask = 3;
  check(format(ctx, &f) == 0);
  std::array<float, 3840 * 3 * 2> input{};
  for (unsigned i = 0; i < input.size(); i += 2) {
    input[i] = 0.3125f;
    input[i + 1] = -0.3125f;
  }
  const auto n = sample_rate / 100;
  const std::array<unsigned, 7> sizes{1, n - 1, n + 1, n / 2, 2 * n + 3, n - 2, 3 * n};
  for (unsigned t = 0; !cancel->stop; ++t) {
    const auto frames = sizes[t % sizes.size()];
    const unsigned flags = t % 211 == 1 ? 1 : t % 29 == 0 ? 4 : 0;
    check(packet(ctx, input.data(), frames, flags) == 0);
    std::this_thread::yield();
  }
  return 2;
}

int main() {
  for (unsigned rate : {8000u, 44100u, 48000u, 96000u, 384000u}) {
    sample_rate = rate;
    std::array<Sink, 4> sinks;
    std::array<webrtc::scoped_refptr<micdrop::AudioDevice>, 4> devices;
    for (unsigned i = 0; i < devices.size(); ++i) {
      auto& d = devices[i];
      d = webrtc::make_ref_counted<micdrop::AudioDevice>(0, "shared");
      check(d->Init() == 0 && d->RegisterAudioCallback(&sinks[i]) == 0);
      d->Authorize();
      check(d->StartRecording() == 0);
    }
    auto progress = [&](unsigned i, unsigned blocks) {
      const auto n = sinks[i].count.load();
      wait_until([&] { return sinks[i].count.load() >= n + blocks; });
    };
    auto cycle = [&](unsigned i) {
      auto& d = devices[i];
      auto& s = sinks[i];
      for (unsigned round = 0; round < 400; ++round) {
        d->SetDesktopMuted(true);
        // Permit the one transport callback that was already in flight.
        const auto n = s.count.load();
        progress(i, 4);
        check(s.last_heard.load() <= n + 1);
        if (round % 5 == 0) {
          check(d->StopRecording() == 0);
          const auto stopped = s.count.load();
          progress(0, 2);
          check(stopped == s.count.load());
          check(d->StartRecording() == 0);
          progress(i, 3);
          check(s.last_heard.load() <= n + 1);
        }
        const auto heard = s.heard.load();
        d->SetDesktopMuted(false);
        d->SetDesktopMuted(false);
        progress(i, 9);
        check(s.heard.load() > heard && !d->Failed());
      }
    };
    std::thread a(cycle, 1), b(cycle, 2), c(cycle, 3);
    a.join();
    b.join();
    c.join();
    for (int i = 3; i >= 0; --i) check(devices[i]->StopRecording() == 0);
    check(sinks[0].count > 0 && sinks[0].heard == sinks[0].count);
    std::printf("rate=%u reference=%u listener_blocks=%u cycles=1200 restarts=240 PASS\n",
                rate, sinks[0].count.load(), sinks[1].count + sinks[2].count + sinks[3].count);
  }
}
