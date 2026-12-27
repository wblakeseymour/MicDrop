#!/usr/bin/env bash
# SPDX-License-Identifier: MPL-2.0
# Arguments: MicDrop checkout, Rattle checkout, compiler path, Kotlin tool bundle.
set -euo pipefail
kit=$(cd "$(dirname "$0")" && pwd)
repo=$(cd "${1:?MicDrop checkout}" && pwd)
lang=$(cd "${2:?Rattle checkout}" && pwd)
compiler=$(realpath "${3:?Rattle compiler}")
tools=$(cd "${4:?Kotlin tool bundle}" && pwd)
work=$(mktemp -d)
echo "Replay in $work"
cd "$work"
mkdir base patched box box/work box/tmp
git -C "$repo" archive ef84c455453876dfe65ba8e1d50cb6bba83bac7a | tar -C base -xf -
git -C "$repo" archive 459abf3063ad75f333fd42f0ae68707a248322fa | tar -C patched -xf -
git -C "$repo" archive 8bd7bfdb2f231bffc0b3c16849d0dc03452f63af apps/android | tar -C patched -xf -
git -C "$lang" archive 3237c1496bb7566637d2bacf51c67d8c984d4e56 rattle/library | tar -C box --strip-components=1 -xf -
install -m 0555 "$compiler" box/rattle
echo 'f33002fbf311d44a0c1d4df229dbcbed5bdb06e401a992fb12f615fdc35747e0  box/rattle' | sha256sum -c -
install -m 0444 "$kit/phone.rt" box/in.rt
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
echo 'd2280cb0db786748fa7bb0bc3a3b1bc1269c49f0ff1e5819a7de762f28e2437f  expected.txt' | sha256sum -c -

awk '{print $1,$2,$3,$4,$5,$6}' expected.txt > phone-android.txt
awk '{print $1,$2,$3,$4,$5,$7}' expected.txt > phone-ios.txt
cp "$kit/Phone.kt" .
cp=$(echo "$tools"/kotlin/*.jar | tr ' ' ':'):$tools/android.jar
p=com.maskarauder.micdrop
for stem in base patched;do
    s="$work/$stem/apps/android/app/src/main/java/com/maskarauder/micdrop"
    files=()
    for f in SessionLifecycle DefaultOutputPolicy OutputSelection BluetoothAudioIdentity MicrophoneSelection \
             HeadsetEndpoint MicrophoneApplyOutcome HeadsetRecovery PauseWindow StreamMode; do
        files+=("$s/$f.kt")
    done
    (echo "package $p"; sed -n '/internal data class MicrophoneView/,/^}/p' "$s/MicrophoneService.kt") >"View-$stem.kt"
    "$tools/jvm/bin/java" -Djava.io.tmpdir="$PWD" -cp "$tools/kotlin/*" \
        org.jetbrains.kotlin.cli.jvm.K2JVMCompiler -no-stdlib -no-reflect -cp "$cp" -jvm-target 17 \
        -d "$stem.jar" "${files[@]}" "View-$stem.kt" Phone.kt
    "$tools/jvm/bin/java" -cp "$stem.jar:$cp" com.maskarauder.micdrop.PhoneKt >"$stem-android.txt"

    echo "Building Swift package for $stem"
    (cd "$stem/apps/ios/MicDropKit"; swift test --force-resolved-versions -j 5) >"$stem-swift.log" 2>&1 || {
        tail -10 "$stem-swift.log"; exit 1
    }
    d="$stem/apps/ios/MicDropKit/.build/debug"
    grep -v -E '/[^/]*Tests?\.build/|/Testing\.build/' \
        "$d/MicDropKitPackageTests.product/Objects.LinkFileList" > "$stem-objects.txt"
    swiftc -I "$d/Modules" "$kit/Phone.swift" @"$stem-objects.txt" -lstdc++ -o "phone-$stem"
    "./phone-$stem" >"$stem-ios.txt"
done
for os in android ios; do
for stem in base patched;do
  paste "phone-$os.txt" "$stem-$os.txt"|awk -v sys="$os" -v tree="$stem" -F'\t' '{
    split($1,x," ");split($2,y," ");if ($1 != $2) {
    d++;if(x[1]!=y[1]||x[2]!=y[2]||x[3]!=y[3]) key++;
    if(x[4]!=y[4]) mute++;if(x[5]!=y[5]) unmute++;if(x[6]!=y[6]) host++;
    if(x[2]==2) playing++;else if(x[2]==3) recovering++;else other++;
    }
  } END{print sys,tree,"states",NR,"mismatches",d+0,"playing",playing+0,"recovering",recovering+0,"other",other+0,"keys",key+0,"mute",mute+0,"unmute",unmute+0,"host",host+0;
  if(NR!=2112 || key || other || unmute || host || (tree=="base" ? (d!=64 || mute!=64 || playing!=32 || recovering!=32) : d!=0)) exit 1}'
done
done
