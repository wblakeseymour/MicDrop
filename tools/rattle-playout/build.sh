#!/usr/bin/env bash
# SPDX-License-Identifier: MPL-2.0
# Usage: bash build.sh MICDROP_SOURCE LINUX_WEBRTC_DEPS DRIVER_FILE PROGRAM
set -euo pipefail
src=$(cd "$1" && pwd)
deps=$(cd "$2" && pwd)
lib="$deps/webrtc/include"
"$deps/clang/bin/clang++" -O2 -std=c++20 -Wall -Wextra -Werror -nostdinc++ \
  -isystem "$deps/libcxx/include" -isystem "$lib" -isystem "$lib/third_party/abseil-cpp" \
  -I"$src/native/rtc" -DWEBRTC_LINUX -DWEBRTC_POSIX -D_LIBCPP_ABI_NAMESPACE=Cr \
  -D_LIBCPP_ABI_VERSION=2 -D_LIBCPP_DISABLE_AVAILABILITY \
  -D_LIBCPP_HARDENING_MODE=_LIBCPP_HARDENING_MODE_EXTENSIVE \
  "$3" "$src/native/rtc/audio_device.cc" "$deps/webrtc/lib/libwebrtc.a" \
  -pthread -ldl -lrt -lm -o "$4"
