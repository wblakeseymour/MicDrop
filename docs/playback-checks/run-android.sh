#!/usr/bin/env bash
# SPDX-License-Identifier: MPL-2.0
set -euo pipefail
: "${repo:?Set repo to the root of the combined checkout}"
: "${cp:?Set cp to the Android and test classpath}"
checks=$(cd "$(dirname "$0")" && pwd)
src="$repo/apps/android/app/src/main/java/com/maskarauder/micdrop"
tests="$repo/apps/android/app/src/test/java/com/maskarauder/micdrop"
tmp=$(mktemp -d)
trap 'rm -f -- "$tmp/MicrophoneView.kt" "$tmp/tests.jar"; rmdir -- "$tmp"' EXIT

# Extract the data class without pulling the foreground service into this JVM test.
{
  echo 'package com.maskarauder.micdrop'
  sed -n '/^internal data class MicrophoneView(/,/^}/p' "$src/MicrophoneService.kt"
} > "$tmp/MicrophoneView.kt"

kotlinc -jvm-target 17 -cp "$cp" -d "$tmp/tests.jar" \
  "$src"/{SessionLifecycle,DefaultOutputPolicy,OutputSelection,BluetoothAudioIdentity}.kt \
  "$src"/{PlaybackPromotion,PauseWindow,PlaybackLookup,StreamMode,HeadsetEndpoint,MicrophoneSelection}.kt \
  "$tests"/{SessionLifecycle,MicrophoneView,PlaybackPromotion,PauseWindow,PlaybackLookup}Test.kt \
  "$tmp/MicrophoneView.kt" "$checks"/{deadline-merged,lookup-merged,promote}.kt

pkg=com.maskarauder.micdrop
java -cp "$tmp/tests.jar:$cp" org.junit.runner.JUnitCore \
  "$pkg".{SessionLifecycle,MicrophoneView,PlaybackPromotion,PauseWindow,PlaybackLookup}Test \
  "$pkg".{PlaybackDeadlineHarness,PlayLookupHarness,CallbackTest}
