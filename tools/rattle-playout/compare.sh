#!/usr/bin/env bash
# SPDX-License-Identifier: MPL-2.0
# Usage: bash compare.sh MICDROP_SOURCE LINUX_WEBRTC_DEPS
set -euo pipefail
src=$(cd "$1" && pwd)
deps=$(cd "$2" && pwd)
lib="$deps/webrtc/include"
"$deps/clang/bin/clang++" -O2 -std=c++20 -Wall -Wextra -Werror -nostdinc++ \
  -isystem "$deps/libcxx/include" -isystem "$lib" -isystem "$lib/third_party/abseil-cpp" \
  -I"$src/native/rtc" -DWEBRTC_LINUX -DWEBRTC_POSIX -D_LIBCPP_ABI_NAMESPACE=Cr \
  -D_LIBCPP_ABI_VERSION=2 -D_LIBCPP_DISABLE_AVAILABILITY \
  -D_LIBCPP_HARDENING_MODE=_LIBCPP_HARDENING_MODE_EXTENSIVE \
  harness.cc "$src/native/rtc/audio_device.cc" "$deps/webrtc/lib/libwebrtc.a" \
  -pthread -ldl -lrt -lm -o compare
timeout 90 ./compare >actual.txt
test "$(wc -l <actual.txt)" = 1350
paste expected.txt actual.txt |awk -F'\t' '
{split($1,row," "); mode=row[3];total[mode]++;if($1!=$2){bad[mode]++;if(bad[mode]==1)print "expected " $1 " actual " $2}}
END{for(i=0;i<6;++i)print "action",i,"cases",total[i],"different",int(bad[i])}'
cmp expected.txt actual.txt
