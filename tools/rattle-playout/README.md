# Comparing MicDrop audio and phone controls with Rattle

A standalone comparison for [MicDrop #195](https://github.com/maskarauder/MicDrop/pull/195). This branch keeps [a Rattle model](playout.rt) separate from MicDrop’s C++ tests and release builds. Neither the model nor the [test driver](harness.cc) opens a recording or playback device.

See also the [phone comparison](#can-mute-interrupt-a-pending-unmute) for Mute during a pending Unmute.

The [desktop capture replay](capture/README.md) checks gaps and two simultaneous listeners with the real WebRTC resampler. It runs independently of the Rattle compiler. A separate [four-phone comparison](capture/README.md#four-phones-sharing-a-capture-device) uses Rattle to predict 190,949 listener blocks while phones join, leave and change Deafen.

## What survives an audio restart?

Each decoder read supplies 480 stereo frames. Left samples increase from 1, and right samples have the opposite sign. Read 120 frames. Stop and restart the same playout device with its microphone still enabled, then read 120 more. The original implementation resumed the old block at 121. The corrected one starts a new block at 481. When muted the output stayed silent, but the old implementation could skip a new decoder read.

| Action | Case count | Before, different | After, different |
| --- | ---: | ---: | ---: |
| 0 · Continue enabled | 225 | 0 | 0 |
| 1 · Restart enabled | 225 | 180 | 0 |
| 2 · Mute | 225 | 0 | 0 |
| 3 · Unmute | 225 | 0 | 0 |
| 4 · Restart muted | 225 | 105 | 0 |
| 5 · Continue muted | 225 | 0 | 0 |

[Recorded results](results.txt) compare the [old implementation](https://github.com/maskarauder/MicDrop/commit/ef84c455453876dfe65ba8e1d50cb6bba83bac7a) against [the patch](https://github.com/wblakeseymour/MicDrop/commit/a530a8d5f6042bacdb68f113b3f0be9abefc74be). The model takes the Cartesian product of 15 callback lengths from 1 to 4800 frames. It predicts how many blocks the decoder supplied, the first and last left sample and the sum of the second read. The driver exercises the real AudioDevice, BridgeMixer, soft clipper and PlayoutBuffer against synthetic endpoints, also checking channel symmetry. One line per case contains prefix length, suffix length, action, decoder reads, first, last and sum. The output was identical on five consecutive patched runs.

The model uses Rattle's Rust dialect and `build --unproved`. This is a finite comparison. It does not establish a formal proof, measure hardware latency, or estimate how often users restart a device. The [permanent regression](../../tests/native/playout_buffer_contract_test.cc) runs in the normal native suite.

### Replay on x86-64 Linux

Use a disposable Linux environment that supports a private network namespace and chroot, with Bash, git, GNU coreutils, tar, awk, sed and cmp. The [Rattle build instructions](https://github.com/anthropics/rattle/tree/3237c1496bb7566637d2bacf51c67d8c984d4e56/rattle) describe compiler and CPU requirements. The MicDrop [Linux dependency bundle](../../docs/DEVELOPMENT.md) used WebRTC 155.8059.2.0 with clang and libcxx.

Supply the Rattle compiler as a local file. The replay requires SHA-256 `f33002fbf311d44a0c1d4df229dbcbed5bdb06e401a992fb12f615fdc35747e0` as reported by [independent compiler builds](https://github.com/anthropics/rattle/issues/13). The test run used this [community-built archive](https://github.com/Kulikov2001/rattle/releases/tag/unofficial-build-3237c14) and a separate checkout of upstream library sources. No compiler binary or third-party dependency is bundled here.

```bash
git clone --single-branch --branch codex/rattle26-kit https://github.com/wblakeseymour/MicDrop.git micdrop-playout
git clone https://github.com/anthropics/rattle.git rattle-source
bash micdrop-playout/tools/rattle-playout/replay.sh \
  micdrop-playout rattle-source /path/to/rattle /path/to/.deps/webrtc/linux
```

The [replay script](replay.sh) works on archived snapshots in a new temporary directory and leaves the results there. The compiler and model run in a separate network namespace with a restricted filesystem view. The Rattle comparison output must match the recorded digest, the old C++ output must reproduce the two mismatch counts and the fixed output must match on all five runs. If namespaces are unavailable use an isolated Linux VM that supports them.

### Two phones on one desktop output

The [shared mixer driver](shared.cc) adds a C++ timing check. A first phone stays enabled and a second one restarts on the same mixer. Both supply the ramp described above. After the first 120 frames the first phone supplies 64 frames alone. At reattachment it should continue at 185. The restarted phone should contribute 481 or silence.

| Second phone | Repeats | Original first sum | Patched first sum | Original decoder reads | Patched decoder reads |
| --- | ---: | ---: | ---: | ---: | ---: |
| Enabled | 8 | 306 | 666 | 1 | 2 |
| Muted | 8 | 185 | 185 | 1 | 2 |

The mixer reports its existing revision while the test withholds the new client's first read for a 50 ms observation window. In the [recorded runs](shared-results.txt), the baseline acknowledged the second phone's unchanged mute state early in 16 of 16 trials. The patch did so in zero. The first phone then continued alone at sample 305 in every trial. This is a scheduling observation on a synthetic device. The script requires correct samples, reads and no early acknowledgement on the patch. The baseline timing count is descriptive because an overloaded scheduler can delay the control thread.

The replay writes `shared-before.txt` and `shared-after.txt` with five columns (muted, trial, early acknowledgement, first mixed sample, restarted phone's decoder reads). This additional C++ check is separate from the 1,350 Rattle predictions.

## Can Mute interrupt a pending Unmute?

The [second Rattle model](phone.rt) checks the phone controls in [#192](https://github.com/maskarauder/MicDrop/pull/192) and [#193](https://github.com/maskarauder/MicDrop/pull/193). A local Mute should remain available when the user wants to silence a pending Unmute in Playing or Recovering. A busy phone should still withhold host controls. Unmute keeps its own restrictions.

| Phone | States per revision | Before, different | After, different |
| --- | ---: | ---: | ---: |
| [Swift](Phone.swift) | 2,112 | 64 | 0 |
| [Kotlin](Phone.kt) | 2,112 | 64 | 0 |

Each [before run](phone-results.txt) differed on local Mute only, split evenly between Playing and Recovering. The other two columns agreed for every input on both revisions. The model enumerates three modes (playback, microphone, duplex) and eleven phases (idle, connecting, playing, recovering, route recovering, pausing, paused, interrupted, switching, stopping, ended). Flag bits 0–5 mean muted, changing, permission granted, previously enabled on phone, app active and capture retained. Android ignores the last two, so some rows repeat Android inputs. Columns are mode, phase, flags, local Mute, local Unmute, Android host offer and iOS host offer.

The Kotlin driver compiles the extracted production `MicrophoneView` with its supporting sources. The Swift driver links the production MicDropCore build. This tests which actions the view offers. Worker scheduling, service callbacks, voice capture and real OS behavior need separate tests. Some combinations deliberately exercise states a phone may never reach.

### Replay the phone controls

Use the two clones above. Fetch the pinned phone commits from the MicDrop fork. The [script](phones.sh) reads both archive snapshots locally. It also runs Swift package tests with the pinned dependencies, which must be cached or available for download. Allow space for two Swift builds.

```bash
git -C micdrop-playout fetch origin \
  459abf3063ad75f333fd42f0ae68707a248322fa \
  8bd7bfdb2f231bffc0b3c16849d0dc03452f63af
bash micdrop-playout/tools/rattle-playout/phones.sh \
  micdrop-playout rattle-source /path/to/rattle /path/to/kotlin-bundle
```

Tested on x86-64 Linux with Swift 6.3.3 and libstdc++. The last argument is a directory with `jvm/bin/java` (JDK 21), `android.jar` and `kotlin/*.jar`. The tested classpath included Kotlin compiler-embeddable, build-tools-api, daemon-embeddable and stdlib 2.5.0, kotlin-reflect 1.6.10, kotlinx-coroutines-core-jvm 1.8.0, annotations 13.0, Guava 33.5.0-android, failureaccess 1.0.3, jspecify 1.0.0, JUnit 4.13.2 and hamcrest-core 1.3. The same compiler digest, isolation and finite-comparison limits apply to both Rattle models.
