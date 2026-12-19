# MicDrop playback checks, December 18, 2026

**Next step** — [verify lock-screen Play with real audio on iPhone and Android](https://github.com/maskarauder/MicDrop/issues/77). The iPhone and Windows [in-app wording check](https://github.com/maskarauder/MicDrop/issues/77#issuecomment-7824712050) used release 0.1.4. Neither phone received the draft fixes during this pass. The Android emulator used a simulated stream receiver.

## Phone checklist

- [ ] Start playback from a saved connection with the microphone off. Pause, check the Windows Stop acknowledgement, and use **Reconnect** in the app. Confirm audible sound. Pause again and lock the phone. On Android wait for the foreground grace period to end. Press the actual lock-screen **Play** once. Confirm exactly one resumed session with sound, then Stop.
- [ ] Allow automatic resume after a short interruption. Expect one restart. Repeat with the phone asleep for over five minutes. Expect silence until an explicit Play. Record the device, OS, build, route, elapsed time and what the desktop showed.
- [ ] On Android press Play and immediately Pause from a headset or system controls. Expect silence. A later Play should resume once. Also try Stop followed by Reconnect during startup. Watch for duplicate streams or a late error from the old attempt.
- [ ] Check the **Paused** and **Off** labels with VoiceOver or TalkBack. During duplex interruption, cancel automatic resume. Use **Resume listen & talk** within five minutes and verify the previous microphone choice. An expired duplex session requires a fresh connection.

The desktop command queue and pending state remain with the owner in [issue #108](https://github.com/maskarauder/MicDrop/issues/108).

## Playback findings

| Change | Observation | Evidence |
| --- | --- | --- |
| [#127](https://github.com/maskarauder/MicDrop/pull/127) | Old notification callbacks could start or stop a retry. With the fix, only the second attempt started. | [Screen-off trace](ui-media-controls.log) · [workflow](https://github.com/wblakeseymour/MicDrop/actions/runs/50417934908) · [callback cases](promote.kt) |
| [#128](https://github.com/maskarauder/MicDrop/pull/128) | A paused session said **Listen · On**. The corrected control and accessibility label both say paused. | [Before](paused-before.png) · [after](paused-after.png) · [interrupted](interrupted.png) · [duplex](duplex.png) · [output off](off.png) · [original properties](ui-before.log) · [updated properties](ui-after.log) |
| [#129](https://github.com/maskarauder/MicDrop/pull/129#issuecomment-7859851442) | A gain at 299,999 ms resumed once. Gain at 300,000 ms or cleanup at that instant after an early gain stayed paused. Repeated loss did not extend the window. Explicit Play worked. | [Trace](deadline-emulator.log) · [workflow](https://github.com/wblakeseymour/MicDrop/actions/runs/50430006739) · [Apple simulator](https://github.com/maskarauder/MicDrop/actions/runs/50429813545/job/155600210333) |
| [#130](https://github.com/maskarauder/MicDrop/pull/130#issuecomment-7859891430) | An already completed saved-link lookup posted its result after Pause. The old player started a fourth stream. The patched player held at three until the next intentional Play. Stop cleared the ticket. | [Baseline trace](rapid-before.log) · [patched trace](rapid-after.log) · [baseline run](https://github.com/wblakeseymour/MicDrop/actions/runs/50430820806) · [patched run](https://github.com/wblakeseymour/MicDrop/actions/runs/50435937429) |

The Android API 35 screenshots use the project's sample computer and injected states. [Earlier UI checks](https://github.com/maskarauder/MicDrop/issues/77#issuecomment-7857424032) inspected accessibility properties. The later runs used the actual service, Media3 player, saved connection store and system commands with a controlled clock, focus events and simulated receiver. The baseline workflow recorded the unwanted restart and completed successfully. The patched workflow asserted the expected state. Keep the fork's `codex/check-android-paused-ui` fixtures out of releases.

### Controlled callback comparisons

| Reproduction | Original | Patched |
| --- | --- | --- |
| Android five-minute window | [5 of 9 failed](before.log) · [source](before.kt) | [9 of 9 passed](after.log) · [source](deadline-merged.kt) |
| Swift interruption and cleanup | [2 of 6 cases failed](swift-before.log) across five assertions · [source](swift-before.swift) | [6 of 6 passed](swift-after.log) · [source](swift-after.swift) |
| Android queued lookup result | [4 of 7 failed](lookup-before.log) · [source](lookup-before.kt) | [7 of 7 passed](lookup-after.log) · [single PR source](lookup-after.kt) · [combined source](lookup-merged.kt) |

The Android totals in individual logs also include repository tests. These simulations isolate callback order with copies of the code at the tested revisions. Refresh the copies when production callbacks change. The separate [Apple simulator result](simulator.log) covers #129 alone, with 185 passed and zero failures or skips. Across #129 and #130, 20 GitHub checks passed and three store jobs were skipped.

## Nine changes tested together

Base [0.1.4](https://github.com/maskarauder/MicDrop/commit/98de26d4e5bc960bf2be88e93ee6431f71d8f5dd). All nine changes applied cleanly in order. The temporary combined source tree was `b063367396495ceac94caf8b1cc0ab439dab99e2`. This branch holds the report and evidence on the original base. Review the individual PRs for product changes.

| PR | Tested revision | Scope |
| --- | --- | --- |
| [#122](https://github.com/maskarauder/MicDrop/pull/122) | [`e2c381361fa0`](https://github.com/maskarauder/MicDrop/commit/e2c381361fa0653d227e6e7ed2c0f96f831f6406) | docs: update Google Play short description copy |
| [#123](https://github.com/maskarauder/MicDrop/pull/123) | [`a49637500596`](https://github.com/maskarauder/MicDrop/commit/a4963750059666e7a5464267ba82bf3def911c7b) | Resolve the default output for each new playback or duplex session |
| [#124](https://github.com/maskarauder/MicDrop/pull/124) | [`c739781e2e6a`](https://github.com/maskarauder/MicDrop/commit/c739781e2e6a683cdbe607098cb17ce29829566b) | Keep removed phones out of the desktop when session start arrives late |
| [#125](https://github.com/maskarauder/MicDrop/pull/125) | [`edbb73f1da59`](https://github.com/maskarauder/MicDrop/commit/edbb73f1da59f29b2f185bc56b65c62376815961) | Explain busy sessions and shared cable totals on iPhone and Android |
| [#126](https://github.com/maskarauder/MicDrop/pull/126) | [`8df979cbab04`](https://github.com/maskarauder/MicDrop/commit/8df979cbab04b35e866e3d448a4e28671ab2bd3e) | Document and test soft clipping with one active microphone |
| [#127](https://github.com/maskarauder/MicDrop/pull/127) | [`312f64eed4e7`](https://github.com/maskarauder/MicDrop/commit/312f64eed4e74d254ca69487fb4ef5015aac2247) | Keep delayed Android playback callbacks from starting or ending a retry |
| [#128](https://github.com/maskarauder/MicDrop/pull/128) | [`f746cbab3a33`](https://github.com/maskarauder/MicDrop/commit/f746cbab3a334417588f6f7d8a2a6bcf4dcc3dc5) | Show paused audio and the microphone choice for duplex resume on both phones |
| [#129](https://github.com/maskarauder/MicDrop/pull/129) | [`8e1f54ff4770`](https://github.com/maskarauder/MicDrop/commit/8e1f54ff477077d2f9c446d4d187e5053f3e5524) | Keep automatic playback resume within five minutes on Android and iPhone |
| [#130](https://github.com/maskarauder/MicDrop/pull/130) | [`2f1612776608`](https://github.com/maskarauder/MicDrop/commit/2f1612776608e65fe89e9e1bf248856af31d82e8) | Honor Pause when Android has already loaded the saved playback connection |

- [647 Swift package tests](swift-nine.log) passed on Linux. The log includes existing unused-result warnings. Changed iOS files passed strict lint and parsing.
- [65 Android JVM checks](all-android.log) passed together, including 43 repository tests and 22 callback simulations.
- [16 native CTest tests](ctest-nine.log) passed on Linux in Release mode with the pinned WebRTC build. [15 Go packages passed under the race detector](go-race-nine.log) and [go vet passed](vet-nine.log).

### Repeat the checks

Use a disposable checkout at the base above, apply the listed PR revisions in order, and compare the source tree with `git rev-parse HEAD^{tree}` before adding any test files. See the [development guide](../DEVELOPMENT.md) for dependencies and fixtures. Temporary directory names in the logs are replaced with `<work>`.

1. Run `./gradlew :app:testDebugUnitTest :app:testReleaseUnitTest` in `apps/android`. For the focused JVM run, use [run-android.sh](run-android.sh) from this evidence directory. Set `repo` to the absolute combined checkout path and `cp` to a colon-separated classpath. Run `repo="$repo" cp="$cp" bash run-android.sh` on Linux. The tested setup used Kotlin 2.5.0, JRE 21, Android API 36 android.jar, Kotlin stdlib, Guava 33.3.1-android, failureaccess 1.0.3, jspecify 1.0.0, JetBrains annotations 13.0, JUnit 4.13.2 and Hamcrest Core 1.3.
2. Run `swift test` in `apps/ios/MicDropKit` with repository fixtures. For the separate timing checks, put one Swift probe at a time in `Tests/MicDropCoreTests/Lifecycle/LocalFocusTest.swift` in a disposable copy and run `swift test --filter LocalFocusTest`. The two probes define the same test class. Run `PlaybackSessionControllerTests` separately on an iPhone simulator.
3. Build the pinned Linux WebRTC configuration with `MICDROP_BUILD_RTC=ON`. Run `ctest --test-dir build/native -C Release --output-on-failure`, `go test -race -count=1 ./...` and `go vet ./...` from the combined checkout root.
