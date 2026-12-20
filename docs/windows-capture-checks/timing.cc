// SPDX-License-Identifier: MPL-2.0
// Append this file to capture_windows.cc to use its internal, time-limited
// capture_run. No audio is saved. The sink ignores the PCM payload entirely.
#include <mmsystem.h>

#include <algorithm>
#include <array>
#include <cstdlib>

// Sleep once, after ReleaseBuffer on the 25th callback.
struct Stats {
  int delay = 0;
  int n = 0;
  bool delayed = false;
  double actual = 0;
  std::chrono::steady_clock::time_point last{};
  std::array<double, 1024> intervals{};
  unsigned maxBurst = 0, burst = 0;
};
static int on_format(void*, const mdw_report*) { return 0; }
static int on_packet(void* context, const float*, uint32_t, uint32_t) {
  auto& s = *static_cast<Stats*>(context);
  auto now = std::chrono::steady_clock::now();
  if (s.n > 0 && s.n < 1024) {
    auto gap = std::chrono::duration<double, std::milli>(now - s.last).count();
    s.intervals[s.n - 1] = gap;
    s.burst = gap < 2.0 ? s.burst + 1 : 1;
    s.maxBurst = std::max(s.burst, s.maxBurst);
  }
  s.last = now;
  if (++s.n == 25 && s.delay > 0) {
    s.delayed = true;
    Sleep(static_cast<DWORD>(s.delay));
    s.actual = std::chrono::duration<double, std::milli>(std::chrono::steady_clock::now() - now).count();
  }
  return 0;
}
int main(int argc, char** argv) {
  const int delay = argc > 1 ? std::atoi(argv[1]) : 0;
  if (delay < 0 || delay > 220) return 2;
  WAVEFORMATEX f{WAVE_FORMAT_PCM, 2, 48000, 192000, 4, 16, 0};
  HWAVEOUT output = nullptr;
  if (waveOutOpen(&output, WAVE_MAPPER, &f, 0, 0, CALLBACK_NULL) != MMSYSERR_NOERROR) {
    std::puts("no_render");
    return 2;
  }
  std::vector<char> silent(192000 * 3, 0);
  WAVEHDR h{};
  h.lpData = silent.data();
  h.dwBufferLength = static_cast<DWORD>(silent.size());
  if (waveOutPrepareHeader(output, &h, sizeof(h)) != MMSYSERR_NOERROR) {
    waveOutClose(output);
    return 2;
  }
  if (waveOutWrite(output, &h, sizeof(h)) != MMSYSERR_NOERROR) {
    waveOutUnprepareHeader(output, &h, sizeof(h));
    waveOutClose(output);
    return 2;
  }
  Sleep(140);
  auto* cancel = mdw_cancel_create();
  Stats s{};
  s.delay = delay;
  mdw_report report{};
  mdw_recording* recording = nullptr;
  mdw_error e{};
  int rc = capture_run("", 1050, 0, cancel, &report, &recording, &e, &s, on_format, on_packet);
  waveOutReset(output);
  waveOutUnprepareHeader(output, &h, sizeof(h));
  waveOutClose(output);
  mdw_cancel_free(cancel);
  if (recording) {
    const auto bytes = mdw_recording_size(recording);
    mdw_recording_free(recording);
    if (bytes != 0) return 3;
  }
  if (rc || s.n < 35 || s.n >= 1024 || (delay && !s.delayed)) {
    std::printf("failed rc=%d error=0x%08x packets=%d\n", rc, static_cast<unsigned>(e.hresult), s.n);
    return 1;
  }
  std::sort(s.intervals.begin(), s.intervals.begin() + s.n - 1);
  std::printf("%d,%.2f,%u,%.2f,%u,%.2f,%.2f,%.2f,%u,%llu,%llu,%llu,%llu,%llu,%llu,%llu,%.2f\n", delay,
              s.actual, report.sample_rate, report.default_period_100ns / 10000.0, report.buffer_frames,
              report.buffer_frames * 1000.0 / report.sample_rate, s.intervals[(s.n - 1) / 2],
              s.intervals[s.n - 2], s.maxBurst, static_cast<unsigned long long>(report.frames),
              static_cast<unsigned long long>(report.packets),
              static_cast<unsigned long long>(report.discontinuities),
              static_cast<unsigned long long>(report.timestamp_errors),
              static_cast<unsigned long long>(report.position_gap_frames),
              static_cast<unsigned long long>(report.position_regressions),
              static_cast<unsigned long long>(report.valid_timestamps), report.elapsed_ms);
  return 0;
}
