#!/usr/bin/env bash
# SPDX-License-Identifier: MPL-2.0
# Run from a MicDrop Git checkout containing both commit objects.
set -euo pipefail
here="$(cd "$(dirname "$0")" && pwd)"
build="$(mktemp -d)"
echo "Building in $build"
for variant in main pr; do
  ref=16485cef74d3bd075432b5153dc6eb8cb40de981
  if [[ "$variant" == pr ]]; then ref=b46aa92bf43f4372a918d03938bb89c77d550828; fi
  src="$build/$variant"
  mkdir -p "$src"
  git archive "$ref" native/platform/windows | tar xf - -C "$src"
  platform="$src/native/platform/windows"
  { cat "$platform/capture_windows.cc"; echo; cat "$here/timing.cc"; } >"$src/test.cc"
  "${CXX:-x86_64-w64-mingw32-g++}" -std=c++20 -O2 -Wall -Wextra -Wpedantic -Werror \
    -I "$platform" "$src/test.cc" -static -lole32 -luuid -lwinmm -o "$build/timing-$variant.exe"
done
echo "Run the two timing executables on Windows."
