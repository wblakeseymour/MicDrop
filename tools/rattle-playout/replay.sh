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
mkdir before after box box/work box/tmp
git -C "$repo" archive ef84c455453876dfe65ba8e1d50cb6bba83bac7a | tar -C before -xf -
git -C "$repo" archive a530a8d5f6042bacdb68f113b3f0be9abefc74be | tar -C after -xf -
git -C "$lang" archive 3237c1496bb7566637d2bacf51c67d8c984d4e56 rattle/library | tar -C box --strip-components=1 -xf -
install -m 0555 "$compiler" box/rattle
echo 'f33002fbf311d44a0c1d4df229dbcbed5bdb06e401a992fb12f615fdc35747e0  box/rattle' | sha256sum -c -
install -m 0444 "$kit/playout.rt" box/in.rt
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
cage /work/check > expected.txt
echo '769e1507f9f00d75dfa9f259ab3dc5506aa01cd489f5c133549c62c3de6f2414  expected.txt' | sha256sum -c -
cp "$kit/harness.cc" "$kit/synthetic.h" "$kit/shared.cc" .
echo "Baseline"
rc=0
bash "$kit/compare.sh" before "$deps" >before.log || rc=$?
cat before.log
test "$rc" = 1
grep -q '^action 1 cases 225 different 180$' before.log
grep -q '^action 4 cases 225 different 105$' before.log
test "$(grep -c 'different 0$' before.log)" = 4
echo "Patched"
bash "$kit/compare.sh" after "$deps" | tee after.log
for round in 2 3 4 5; do
    timeout 90 ./compare >actual.txt
    cmp expected.txt actual.txt
done
echo "All 1350 cases agree on five consecutive runs."
for tree in before after; do
    bash "$kit/build.sh" "$tree" "$deps" shared.cc shared
    timeout 40 ./shared > "shared-$tree.txt"
    awk -v tree="$tree" '
      { muted=$1; early+=$3; expected=muted?185:(tree=="before"?306:666)
        if($4!=expected || $5!=(tree=="before"?1:2)) bad++
      }
      END {
        print tree,NR,"shared mixer restarts,",early+0,"acknowledged before first pull,",bad+0,"unexpected samples or reads"
        if(NR!=16 || bad || (tree=="after" && early)) exit 1
      }' "shared-$tree.txt"
done
