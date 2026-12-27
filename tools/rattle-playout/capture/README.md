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
