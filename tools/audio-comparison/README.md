# MicDrop audio comparison

This is the optional test kit for [MicDrop #191](https://github.com/maskarauder/MicDrop/pull/191). It runs on Linux or WSL outside the app. It generates its own input and never opens a microphone. The app and its C++ regression tests build without HolyC.

## What it caught

A missing CoreAudio timestamp could make MicDrop discard valid audio. The Linux report counted holes instead of flagged packets. On the original code the two models disagreed on 81 of 256 timestamp sequences and 56 of 64 Linux sequences. All 208,412 PCM checks agreed. After the fix all 208,732 lines matched exactly with both GCC and Clang. These are exhaustive counts for the short event sequences below. They say nothing about the frequency of failures on a real device.

In the optional WebRTC test, four 120-frame stereo slices at 48 kHz should fill one 10 ms block. Dropping just the second timestamp produced zero output frames before the fix and 480 correct frames after. The controls produced 480 in both versions with uninterrupted timestamps and zero with a real gap. In the gap case only half a block is available after the interruption. See [the recorded results](results.txt).

## Run the comparison

Use Linux x86-64 with Git, Bash, CMake, Make, GCC, G++, Clang++, GNU coreutils, awk, sed and the [HCC build prerequisites](https://github.com/Jamesbarford/holyc-lang/tree/150c0e4d4059d6433c833c528728f84608ff3d03). Use a local directory with no spaces in its path. Standard user access is enough. The commands below compile and run the pinned compiler from source.

```bash
git clone --single-branch --branch codex/mega26-audio-checks https://github.com/wblakeseymour/MicDrop.git md-audio
git clone https://github.com/Jamesbarford/holyc-lang.git hcc-source
bash md-audio/tools/audio-comparison/replay.sh md-audio hcc-source
```

To include the actual audio hub, pass the absolute path of a prepared MicDrop Linux WebRTC dependency directory as a third argument. It must contain `webrtc`, `libcxx` and `clang` as described in [the project build guide](../../docs/DEVELOPMENT.md). The recorded run used WebRTC 155.8059.2.0.

```bash
bash md-audio/tools/audio-comparison/replay.sh md-audio hcc-source /path/to/.deps/webrtc/linux
```

The script makes a new temporary directory, prints its location and leaves the builds and logs there for inspection. It reads only committed snapshots of the two repositories, with no global install or changes to either checkout. A baseline mismatch is required. The script also verifies the SHA-256 of the reference output before comparing the fixed build.

## How the checks work

- [MicDropChecks.HC](MicDropChecks.HC) uses integer arithmetic. It enumerates every PCM16 value, 131,077 values on a half-unit grid around saturation and 513 values at each valid width from 2 through 24 bits. Four timestamps each have four states. Six Linux events can each be a hole or a packet.
- [compare.sh](compare.sh) exercises MicDrop’s sample conversion, the production CoreAudio callback with stand-in platform types, and the two relevant Linux packet-processing blocks. It checks real flags as well as counters. The snippets are selected by source boundaries in the two pinned revisions. Review those boundaries before adapting this kit to a different version.
- [hub.sh](hub.sh) feeds the callback output through MicDrop’s CaptureHub and WebRTC resampler. The only synthetic parts are the OS input, timing source and samples. Both runs share the same hub implementation. Every output sample is checked.
- [replay.sh](replay.sh) compares [115899d](https://github.com/maskarauder/MicDrop/commit/115899d31eeb37248174b36e32afeecad7149911) with [f719aa6](https://github.com/wblakeseymour/MicDrop/commit/f719aa693b62da2105be1c597f63bd37b1a61b0f) and builds HCC v0.0.17-beta from [150c0e4](https://github.com/Jamesbarford/holyc-lang/commit/150c0e4d4059d6433c833c528728f84608ff3d03).

The repository’s permanent checks are [pcm_contract_test.cc](../../tests/native/pcm_contract_test.cc) and [audio_hub_test.cc](../../native/rtc/audio_hub_test.cc). Real CoreAudio hardware behavior, physical latency and the likelihood of a missing timestamp are outside this test.
