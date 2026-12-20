# Windows loopback timing check

December 20, 2026. Local evidence for [MicDrop PR #150](https://github.com/maskarauder/MicDrop/pull/150). The harness and measurements are separate from the product change.

## What changed on this PC

One Windows playback endpoint reported a 48 kHz mix rate and a 10 ms default period. [Main at 16485ce](https://github.com/maskarauder/MicDrop/commit/16485cef74d3bd075432b5153dc6eb8cb40de981) received a 1,056-frame buffer (22 ms). [PR #150 at b46aa92](https://github.com/maskarauder/MicDrop/pull/150/commits/b46aa92bf43f4372a918d03938bb89c77d550828) received 4,800 frames (100 ms). In five uninterrupted trials per build, both had zero position gaps and median callback intervals of 10.03–10.04 ms.

The table gives medians from five trials per build per condition. All values are milliseconds. Windows can wake the thread later than requested, so the actual pause columns matter. A gap is missing capture time inferred from hardware positions.

| Requested pause | Actual on main | Actual on PR | Gap on main | Gap on PR |
| ---: | ---: | ---: | ---: | ---: |
| 0 | 0.00 | 0.00 | 0 | 0 |
| 50 | 56.47 | 55.75 | 28 | 0 |
| 85 | 99.50 | 86.96 | 68 | 0 |
| 130 | 133.37 | 132.06 | 108 | 30 |
| 200 | 211.18 | 208.77 | 188 | 100 |

All ten PR runs at the two shorter nonzero pauses had zero missing frames. All ten comparable baseline runs had gaps. All trials at 130 ms and 200 ms had gaps on both builds. The PR often delivered several callbacks close together while draining the backlog. The longest observed run at 85 ms was eight callbacks with adjacent intervals below 2 ms.

A [second 50-trial run](repeat.csv) using the scripts in this folder confirmed the same pattern. Median gap durations matched the first run except for main at the requested 200 ms delay (178 ms on repeat). The same two shorter delays produced zero position gaps on the PR in all ten repeated trials. The repeated run also had zero timestamp errors and regressions.

These trials measure capture continuity. They do not isolate thread priority from buffer sizing or measure microphone return, end-to-end latency, battery life, or what a listener hears. A deliberate sleep also differs from an actual driver or scheduling stall. The next useful experiment would match host catch-up bursts to receiver discards, concealment and output underruns in the same session, first with one phone and then with several.

## Reproduce

1. Use a MicDrop Git checkout with both commits available. If needed, fetch the PR from the upstream remote with `git fetch origin refs/pull/150/head`. The harness pins both revisions. Run [build.sh](build.sh) in Bash with Git, tar and a C++20 MinGW-w64 toolchain. I used GCC 13 in Linux. The script extracts each version into a fresh temporary directory, appends [timing.cc](timing.cc) to a private copy of the capture implementation and builds both executables.
2. Copy the two executables and [run.ps1](run.ps1) into an empty directory on Windows. Use a quiet default playback endpoint. Run `.\run.ps1` there from PowerShell. It alternates build order across five rounds and writes `local-results.csv`. The test plays digital silence to keep the engine active. Loopback processes whatever is on the default output during the test. Recording is disabled and the harness writes only timing data and counts.
3. Compare with [results.csv](results.csv). Each trial runs the existing `capture_run` for 1,050 ms with a test packet sink. That sink ignores the sample payload, waits once after the 25th buffer release and measures actual wait time with a monotonic clock. The no-delay control skips the wait.

## Reading the CSV

- `delay` and `actual` are the requested and measured pause. `elapsed` is total capture time. These and the columns ending in `Ms` use milliseconds.
- `capacity`, `frames` and `gapFrames` count frames. Compute gap time as `1000 * gapFrames / rate`. The rate is frames per second. The first packet has no prior position to compare.
- `packets` counts callbacks. `valid` counts usable position timestamps. All 100 trials had `valid == packets`, zero timestamp errors and zero position regressions. The discontinuity count excludes the first packet.
- `burst` measures the longest group of callbacks separated by less than 2 ms. The interval column uses the upper middle interval when there is an even count. No device identifiers, endpoint names or audio samples are included.
