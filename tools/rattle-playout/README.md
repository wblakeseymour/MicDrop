# What survives an audio restart?

A standalone comparison for [MicDrop #195](https://github.com/maskarauder/MicDrop/pull/195). This branch keeps [a Rattle model](playout.rt) separate from MicDrop’s C++ tests and release builds. Neither the model nor the [test driver](harness.cc) opens a recording or playback device.

## Reproduction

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

## Replay on x86-64 Linux

Use a disposable Linux environment that supports a private network namespace and chroot, with Bash, git, GNU coreutils, tar, awk, sed and cmp. The [Rattle build instructions](https://github.com/anthropics/rattle/tree/3237c1496bb7566637d2bacf51c67d8c984d4e56/rattle) describe compiler and CPU requirements. The MicDrop [Linux dependency bundle](../../docs/DEVELOPMENT.md) used WebRTC 155.8059.2.0 with clang and libcxx.

Supply the Rattle compiler as a local file. The replay requires SHA-256 `f33002fbf311d44a0c1d4df229dbcbed5bdb06e401a992fb12f615fdc35747e0` as reported by [independent compiler builds](https://github.com/anthropics/rattle/issues/13). The test run used this [community-built archive](https://github.com/Kulikov2001/rattle/releases/tag/unofficial-build-3237c14) and a separate checkout of upstream library sources. No compiler binary or third-party dependency is bundled here.

```bash
git clone --single-branch --branch codex/rattle26-kit https://github.com/wblakeseymour/MicDrop.git micdrop-playout
git clone https://github.com/anthropics/rattle.git rattle-source
bash micdrop-playout/tools/rattle-playout/replay.sh \
  micdrop-playout rattle-source /path/to/rattle /path/to/.deps/webrtc/linux
```

The [replay script](replay.sh) works on archived snapshots in a new temporary directory and leaves the results there. The compiler and model run in a separate network namespace with a restricted filesystem view. The Rattle comparison output must match the recorded digest, the old C++ output must reproduce the two mismatch counts and the fixed output must match on all five runs. If namespaces are unavailable use an isolated Linux VM that supports them.
