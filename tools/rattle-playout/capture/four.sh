#!/usr/bin/env bash
# SPDX-License-Identifier: MPL-2.0
# Arguments: MicDrop checkout, Rattle checkout, compiler path, WebRTC dependency directory.
set -euo pipefail
kit=$(cd "$(dirname "$0")" && pwd)
repo=$(cd "${1:?MicDrop checkout}" && pwd)
lang=$(cd "${2:?Rattle checkout}" && pwd)
compiler=$(realpath "${3:?Rattle compiler}")
deps=$(cd "${4:?MicDrop Linux WebRTC dependencies}" && pwd)
work=$(mktemp -d)
echo "Replay in $work"
cd "$work"
mkdir baseline fixed box box/work box/tmp box/library
git -C "$repo" archive 8fb176b0210924a748a82e387d88aff6db434ed2 native/rtc native/platform/windows | tar -C baseline -xf -
git -C "$repo" archive abd02fd33f79bb0bb0ef5de8069967cb47ad6922 native/rtc native/platform/windows | tar -C fixed -xf -
git -C "$lang" archive 3237c1496bb7566637d2bacf51c67d8c984d4e56:rattle/library | tar -C box/library -xf -
install -m 0555 "$compiler" box/rattle
echo 'f33002fbf311d44a0c1d4df229dbcbed5bdb06e401a992fb12f615fdc35747e0  box/rattle' | sha256sum -c -
install -m 0444 "$kit/four.rt" box/in.rt
chmod -R a+rX box/library
bin=$(command -v unshare)
root=$(command -v chroot || echo /usr/sbin/chroot)
if [[ $EUID == 0 ]]; then
    chown 65534:65534 box/work box/tmp
    runner=("$bin" --net -- "$root" --userspec=65534:65534 "$work/box")
else
    runner=("$bin" --user --map-root-user --net -- "$root" "$work/box")
fi
cage() { env -i HOME=/work TMPDIR=/tmp PATH=/ "${runner[@]}" "$@"; }
ulimit -s 32768
cage /rattle build --unproved --crate-name check --output /work/check \
    --library-crates core,os,access,heap,global,alloc,std \
    core=/library/core/src/lib.rt os=/library/os/src/lib.rt,core \
    access=/library/access/src/lib.rt,core,os heap=/library/heap/src/lib.rt,core,access,os \
    global=/library/global/src/lib.rt,core alloc=/library/alloc/src/lib.rt,core,global \
    std=/library/std/src/lib.rt,core,access,alloc,global,heap,os \
    check=/in.rt,core,std
cage /work/check > schedule.txt
echo 'b41b3e1bd7275ef0737d5054bd4286b0340ac10f94ae3a0a1cbd68806d1817b4  schedule.txt' | sha256sum -c -
for v in baseline fixed; do
    bash "$kit/../build.sh" "$v" "$deps" "$kit/four.cc" "$v/driver"
    echo "$v" >> results.txt
    timeout 90 "./$v/driver" "$v" < schedule.txt >> results.txt 2> "$v.log" || {
        cat "$v.log" >&2
        exit 1
    }
done
cat results.txt
cmp "$kit/four-results.txt" results.txt
