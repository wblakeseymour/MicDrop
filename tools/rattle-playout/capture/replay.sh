#!/usr/bin/env bash
# SPDX-License-Identifier: MPL-2.0
# Arguments: MicDrop checkout with all three commits, WebRTC Linux deps.
set -euo pipefail
kit=$(cd "$(dirname "$0")" && pwd)
repo=$(cd "${1:?MicDrop checkout}" && pwd)
deps=$(cd "${2:?WebRTC dependencies}" && pwd)
work=$(mktemp -d)
echo "Results in $work"
cd "$work"
build() {
  local tree=$1 revision=$2
  mkdir "$tree"
  git -C "$repo" archive "$revision" native/rtc native/platform/windows | tar -C "$tree" -xf -
  bash "$kit/../build.sh" "$tree" "$deps" "$kit/capture.cc" "$tree/driver"
}
build original 41454cf7406178bff4b40664c4e6d78ed5f942f0
build reset 8fb176b0210924a748a82e387d88aff6db434ed2
build fresh abd02fd33f79bb0bb0ef5de8069967cb47ad6922

# Stream PCM through FIFOs instead of storing almost 2 GB. Wait for each
# producer as well as cmp, so two crashes cannot look like matching output.
compare() {
  local mode=$1 old=$2 new=$3
  mkfifo "$mode-old" "$mode-new"
  timeout 600 "./$old/driver" "$mode" original > "$mode-old" 2> "$mode-old.log" &
  local a=$!
  timeout 600 "./$new/driver" "$mode" patched > "$mode-new" 2> "$mode-new.log" &
  local b=$!
  local rc=0
  timeout 620 cmp "$mode-old" "$mode-new" || rc=1
  wait "$a" || rc=1
  wait "$b" || rc=1
  cat "$mode-old.log" "$mode-new.log"
  test "$rc" = 0
  echo "$mode controls byte-identical"
}
compare gaps original reset
compare listeners reset fresh
