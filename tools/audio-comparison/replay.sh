#!/usr/bin/env bash
# SPDX-License-Identifier: MPL-2.0
# Bash on Linux. Arguments are local Git checkouts containing the named commits.
# Optional third argument is MicDrop's prepared Linux WebRTC dependency directory.
set -euo pipefail
kit=$(cd "$(dirname "$0")" && pwd)
repo=$(cd "${1:?MicDrop Git checkout}" && pwd)
hc=$(cd "${2:?HolyC compiler Git checkout}" && pwd)
deps=""
if [[ -n "${3:-}" ]]; then deps=$(cd "$3" && pwd);fi
work=$(mktemp -d)
echo "Isolated replay in $work"
cd "$work"
mkdir before after hccsrc home prefix prefix/lib prefix/include
git -C "$repo" archive 115899d31eeb37248174b36e32afeecad7149911 | tar -C before -xf -
git -C "$repo" archive f719aa693b62da2105be1c597f63bd37b1a61b0f | tar -C after -xf -
git -C "$hc" archive 150c0e4d4059d6433c833c528728f84608ff3d03 | tar -C hccsrc -xf -
cp "$kit/MicDropChecks.HC" .
(
    export HOME="$work/home"
    export PATH="$work:$PATH"
    export LD_LIBRARY_PATH="$work/prefix/lib"
    cmake -S hccsrc/src -B hbuild -DCMAKE_INSTALL_PREFIX="$work/prefix" -DCMAKE_C_COMPILER=gcc -DCMAKE_BUILD_TYPE=Release -DHCC_ENABLE_JIT=on
    cmake --build hbuild -j 4
    cp hccsrc/src/holyc-lib/tos.HH prefix/include/
    (cd hccsrc/src/holyc-lib && "$work/hcc" -fPIC -lib tos --install-dir="$work/prefix" ./all.HC)
    "$work/hcc" --install-dir="$work/prefix" -o hcheck MicDropChecks.HC
    ./hcheck >expected.txt
) > hcc-build.log 2>&1 || { tail -15 hcc-build.log; exit 1; }
echo '173990b69745f075d0c5610b4a8de0a9e027c90d878c89de477bf62c8cd4f0b0  expected.txt' | sha256sum -c -
echo 'Baseline (expect differences)'
status=0
CXX=g++ bash "$kit/compare.sh" before >before.log || status=$?
cat before.log
test "$status" = 1
grep -q 'timing: 256 checked, 81 differed' before.log
grep -q 'holes: 64 checked, 56 differed' before.log
for compiler in g++ clang++; do
    echo "Patched with $compiler"
    CXX="$compiler" bash "$kit/compare.sh" after | tee "after-$compiler.log"
    cmp expected.txt actual.txt
done
if [[ -n "$deps" ]]; then
    cmake -S after -B build -DCMAKE_C_COMPILER="$deps/clang/bin/clang" \
      -DCMAKE_CXX_COMPILER="$deps/clang/bin/clang++" -DWEBRTC_DEPS_DIR="$deps" \
      -DMICDROP_BUILD_TESTS=ON -DMICDROP_BUILD_RTC=ON -DCMAKE_BUILD_TYPE=Release
    cmake --build build --target rtc_audio_hub_test -j 4
    ./build/native/rtc/rtc_audio_hub_test
    for stage in before after; do
        echo "CaptureHub $stage"
        bash "$kit/hub.sh" "$stage" build "$deps" | tee "frames-$stage.log"
    done
    grep -q 'missing timestamp .* 1 discontinuities | 0 output frames' frames-before.log
    grep -q 'missing timestamp .* 0 discontinuities | 480 output frames' frames-after.log
    grep -q 'real 120-frame gap .* 1 discontinuities | 0 output frames' frames-after.log
    grep -q 'contiguous .* 0 discontinuities | 480 output frames' frames-after.log
fi
echo 'Replay passed.'
