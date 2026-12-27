# Desktop capture across a gap or a listener change

This standalone C++ replay uses MicDrop's own capture hub, audio devices and pinned WebRTC resampler. The desktop endpoint supplies synthetic stereo data. The consumers read the samples at the WebRTC recording callback. No microphone, audio server, network peer, app packages or Rattle compiler are needed for this reproducer.

## Replay

On x86-64 Linux use Bash, git, tar, GNU coreutils, cmp and the same Linux WebRTC dependency directory used by the MicDrop build. The dependencies include the pinned compiler, libc++ and WebRTC. Start with a clean clone of this fork's comparison branch.

```bash
git clone --single-branch --branch codex/rattle26-kit https://github.com/wblakeseymour/MicDrop.git micdrop-kit
git -C micdrop-kit fetch origin \
  41454cf7406178bff4b40664c4e6d78ed5f942f0 \
  8fb176b0210924a748a82e387d88aff6db434ed2 \
  abd02fd33f79bb0bb0ef5de8069967cb47ad6922
bash micdrop-kit/tools/rattle-playout/capture/replay.sh micdrop-kit /path/to/.deps/webrtc/linux
```

[The script](replay.sh) archives only the required native sources in a fresh temporary directory. It prints that directory and keeps its logs there. Two programs stream their control samples through named pipes to `cmp`. The script checks both exit codes and the byte comparison. No raw recording is saved.

## Results

| Change | Scenarios per revision | Expected silent | With old samples before | With old samples after |
| --- | ---: | ---: | ---: | ---: |
| [#203, a real capture gap](https://github.com/maskarauder/MicDrop/pull/203) | 11,283 | 3,761 | 3,760 | 0 |
| [#211, new or resumed listener](https://github.com/maskarauder/MicDrop/pull/211) | 120,352 | 45,132 | 45,129 | 0 |

[Run output](results.txt) and [driver](capture.cc). A case counts once if either channel in the expected silent interval contains a nonzero sample. This deliberately stresses edge cases. The ratio does not estimate the frequency of problems in real sessions.

### What a gap should clear

Compare [41454cf](https://github.com/maskarauder/MicDrop/commit/41454cf7406178bff4b40664c4e6d78ed5f942f0) with [8fb176b](https://github.com/maskarauder/MicDrop/commit/8fb176b0210924a748a82e387d88aff6db434ed2). At 3,761 input rates from 8,000 to 384,000 Hz in 100 Hz steps, feed a full constant block, an optional partial block, then silence. Only the real discontinuity should clear the resampler history. The two uninterrupted controls at each rate, including the timestamp-only flag, stay byte-identical across revisions. At 48 kHz the conversion is already a passthrough.

### What a new listener should hear

Compare [8fb176b](https://github.com/maskarauder/MicDrop/commit/8fb176b0210924a748a82e387d88aff6db434ed2) with [abd02fd](https://github.com/wblakeseymour/MicDrop/commit/abd02fd33f79bb0bb0ef5de8069967cb47ad6922). Keep the first listener active. At each rate, split the next block at zero, one, half or all but one frame. The second phone joins, comes off Deafen, toggles Deafen on and off, or repeats a request to stay enabled. The new signal is either silence or a negative sample value. A final negative block verifies recovery.

The affected listener gets silence for any mixed block and for one additional block when a filter is in use. It then gets the same samples as the uninterrupted phone. Repeated requests to stay enabled must leave the whole stream unchanged. All four blocks delivered to the first listener matched byte for byte in every scenario.

The allocation counter covers ordinary C++ `new` and `new[]` on the thread while it calls the packet sink. It does not count direct malloc, aligned allocation or other threads. The tests end before encoding and do not measure a physical playback path.

## Four phones sharing a capture device

[four.rt](four.rt) generates a repeatable schedule and an expected delivery mask for each input packet. The first phone stays on. At every step one of the other three starts or stops recording, changes Deafen, or repeats the current state. A stop followed by a start represents a pause and resume of its recording device. Packet sizes range from zero to three 10 ms blocks. The schedule also includes true capture gaps and timestamp-only warnings.

The model counts source frames since each phone became audible. At 48 kHz input the first fully fresh block is audible. At other input rates a second fresh block covers resampler history. A true capture gap starts a new timeline with a clean filter. The model never reads MicDrop's packet IDs, client slots or audio samples.

The [C++ driver](four.cc) applies the schedule to the real shared capture hub and WebRTC resampler. Its synthetic stereo signal changes with each packet and has opposite channel signs. A stopped device must receive no callbacks. Each active device must receive exactly the right number of callbacks. The driver compares both channels of every expected silent delivery with zeros and every audible delivery with the uninterrupted reference phone.

| Measurement | Before [#211](https://github.com/maskarauder/MicDrop/pull/211) | With #211 |
| --- | ---: | ---: |
| Total listener blocks | 190,949 | 190,949 |
| Expected silent blocks | 83,070 | 83,070 |
| Unexpected audio during those blocks | 19,192 | 0 |
| Missing or different audible blocks | 0 | 0 |

[Recorded output](four-results.txt) covers 4,096 steps at each of 15 input rates from 8 to 384 kHz. All four devices were attached for 18,272 of 61,440 steps. The schedule includes 2,654 capture gaps. Operations occur between packet callbacks. This tests delivery rules under many state changes. It does not exercise overlapping control calls, encoding, network delivery, physical phones or speaker synchronization. The Rattle build uses `--unproved`, so this is a comparison test and carries no formal proof.

### Run the four-phone comparison

Use the MicDrop checkout and pinned fetch above. The [Rattle setup](../README.md#replay-on-x86-64-linux) describes the compiler hash and isolation requirements. The script checks the compiler and generated schedule hashes, runs the compiler and model in a separate network namespace with a restricted filesystem, and verifies both sets of results. It prints the temporary directory containing logs and the schedule. The accompanying two-listener comparison still works without Rattle.

```bash
git clone --no-checkout https://github.com/anthropics/rattle.git rattle-source
bash micdrop-kit/tools/rattle-playout/capture/four.sh \
  micdrop-kit rattle-source /path/to/rattle /path/to/.deps/webrtc/linux
```

## Concurrent controls during capture

A [separate C++ stress test](concurrent.cc) runs three independent control threads while capture continues on a fourth thread. The first phone stays audible. Each of the other phones enters Deafen, sometimes stops and restarts recording while deafened, then receives two requests to leave Deafen. The driver varies input packet sizes and injects gaps and timestamp errors. It allows one callback that was already in flight when Deafen took effect. It checks for silence after that, no callbacks after stopping, resumed audio, and uninterrupted nonzero blocks for the first phone.

[The script](concurrent.sh) uses the same MicDrop checkout and WebRTC dependencies as the two-listener replay. It runs without Rattle.

```bash
bash micdrop-kit/tools/rattle-playout/capture/concurrent.sh micdrop-kit /path/to/.deps/webrtc/linux
```

Three passes at 8, 44.1, 48, 96 and 384 kHz completed 18,000 Deafen cycles and 3,600 recording restarts with all checks passing on `abd02fd`. Callback counts vary with scheduling. These tests run faster than real time on synthetic inputs and do not establish playback latency or rule out every possible race.
