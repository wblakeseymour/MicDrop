#!/usr/bin/env bash
# SPDX-License-Identifier: MPL-2.0
# Arguments: MicDrop checkout with #211, WebRTC dependency directory.
set -euo pipefail
kit=$(cd "$(dirname "$0")" && pwd)
repo=$(cd "${1:?MicDrop checkout}" && pwd)
deps=$(cd "${2:?WebRTC dependencies}" && pwd)
work=$(mktemp -d)
echo "Replay in $work"
git -C "$repo" archive abd02fd33f79bb0bb0ef5de8069967cb47ad6922 native/rtc native/platform/windows | tar -C "$work" -xf -
bash "$kit/../build.sh" "$work" "$deps" "$kit/concurrent.cc" "$work/driver"
for run in 1 2 3; do
    timeout 60 "$work/driver" | tee "$work/run-$run.txt"
done
