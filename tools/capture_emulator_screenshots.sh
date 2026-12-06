#!/usr/bin/env bash
# SPDX-License-Identifier: MPL-2.0
# SCRATCH ONLY, never for a pull request: forces the launcher's "isn't responding"
# prompt in the CI emulator and runs the screenshot capture without and with the guard.
set -uo pipefail

TMP="${RUNNER_TEMP:-/tmp}"
TEST_CLASS=com.maskarauder.micdrop.PlayStoreScreenshotsTest
log() { echo "[scratch] $*"; }
focus() { adb shell dumpsys window 2>/dev/null | tr -d '\r' | grep -E 'mCurrentFocus=|mFocusedApp=' | sed 's/^ *//' | sort -u | tr '\n' ' '; }

adb wait-for-device
adb shell wm size 1080x1920
adb shell wm density 420
adb shell settings put system accelerometer_rotation 0
adb shell settings put system user_rotation 0
adb shell input keyevent KEYCODE_WAKEUP
adb shell wm dismiss-keyguard
log "after setup: $(focus)"

declare -A TEST_RC CHECK_RC CHECK_MSG

reset_device_dir() {
  adb shell rm -rf /data/local/tmp/micdrop-screenshots
  adb shell mkdir -p /data/local/tmp/micdrop-screenshots
  adb logcat -c >/dev/null 2>&1 || true
}

collect() { # label
  local label=$1
  log "$label: test exit ${TEST_RC[$label]}; focus after the test: $(focus)"
  adb logcat -d -s PlayStoreScreenshots:V 2>/dev/null | grep -v '^-----' | tail -n 20 | sed "s/^/[scratch] $label logcat: /"
  local raw="$TMP/raw-$label" out="$TMP/out-$label"
  rm -rf "$raw" "$out"; mkdir -p "$raw" "$out"
  adb pull /data/local/tmp/micdrop-screenshots/. "$raw/" >/dev/null 2>&1
  log "$label: raw files: $(ls "$raw" | tr '\n' ' ')"
  CHECK_MSG[$label]="$(python3 ../../tools/play_store_screenshots.py normalize "$raw" "$out" 2>&1)"
  CHECK_RC[$label]=$?
  log "$label: check exit ${CHECK_RC[$label]}: ${CHECK_MSG[$label]}"
  python3 - "$raw" "$label" <<'PY'
import sys
from pathlib import Path
sys.path.insert(0, str(Path("../../tools").resolve()))
import play_store_screenshots as p
raw, label = Path(sys.argv[1]), sys.argv[2]
for name in p.EXPECTED_SCREENSHOTS:
    f = raw / name
    if not f.is_file():
        print(f"[scratch] {label} pixels: {name} missing"); continue
    w, h, ct, px = p.decode_png_full(f.read_bytes())
    bpp = 4 if ct == 6 else 3
    at = lambda x, y: tuple(px[(y * w + x) * bpp:(y * w + x) * bpp + 3])
    slate = sum(1 for y in range(0, h, 8) for x in range(0, w, 8)
                if 20 <= px[(y*w+x)*bpp] <= 56 and 28 <= px[(y*w+x)*bpp+1] <= 68 and 36 <= px[(y*w+x)*bpp+2] <= 82)
    print(f"[scratch] {label} pixels: {name} {w}x{h} corner={at(20, 90)} left-mid={at(15, 1000)} centre={at(540, 1000)} slate={slate}/{(h // 8) * (w // 8)}")
PY
}

# Phase 0: the normal flow through Gradle with the guard, no prompt.
reset_device_dir
log "normal: focus before the test: $(focus)"
./gradlew --no-daemon \
  -PmicdropEmulatorScreenshots=true \
  :app:connectedDebugAndroidTest \
  -Pandroid.testInstrumentationRunnerArguments.class=$TEST_CLASS \
  -Pandroid.testInstrumentationRunnerArguments.micdropScreenshots=true
TEST_RC[normal]=$?
grep -rhs -A4 '<failure' app/build/outputs/androidTest-results/ 2>/dev/null | head -n 12 | sed "s/^/[scratch] normal test failure: /"
collect normal

# The forced-prompt phases run the instrumentation directly, so nothing is installed
# (and no package broadcast reaches the frozen launcher) between the prompt and the capture.
APP_APK="$(find app/build/outputs/apk -path '*/debug/*' -name '*.apk' ! -path '*androidTest*' | head -n 1)"
TEST_APK="$(find app/build/outputs/apk -path '*androidTest*' -name '*.apk' | head -n 1)"
log "apks: app=$APP_APK test=$TEST_APK"
adb install -r -t "$APP_APK" 2>&1 | tail -n 1 | sed 's/^/[scratch] install app: /'
adb install -r -t "$TEST_APK" 2>&1 | tail -n 1 | sed 's/^/[scratch] install test: /'
COMPONENT="$(adb shell pm list instrumentation | tr -d '\r' | grep 'com.maskarauder.micdrop' | head -n 1 | sed -E 's/^instrumentation:([^ ]+).*/\1/')"
log "instrumentation component: $COMPONENT"

instrument() { # label [extra am-instrument args...]
  local label=$1; shift
  reset_device_dir
  log "$label: focus before the test: $(focus)"
  adb shell am instrument -w -e class $TEST_CLASS -e micdropScreenshots true "$@" "$COMPONENT" > "$TMP/instrument-$label.txt" 2>&1
  tr -d '\r' < "$TMP/instrument-$label.txt" | grep -v '^$' | head -n 25 | sed "s/^/[scratch] $label instrument: /"
  if grep -q '^OK (' "$TMP/instrument-$label.txt"; then TEST_RC[$label]=0; else TEST_RC[$label]=1; fi
  collect "$label"
}

inject_anr() {
  adb shell input keyevent KEYCODE_HOME
  sleep 5
  log "inject: at home: $(focus)"
  LAUNCHER_PID="$(adb shell pidof com.google.android.apps.nexuslauncher | tr -d '\r' | awk '{print $1}')"
  log "inject: launcher pid=${LAUNCHER_PID:-none}"
  [ -n "${LAUNCHER_PID:-}" ] || return 1
  adb shell "su 0 kill -STOP $LAUNCHER_PID" 2>&1 | sed 's/^/[scratch] inject su: /'
  adb shell "su 0 grep State /proc/$LAUNCHER_PID/status" 2>&1 | tr -d '\r' | sed 's/^/[scratch] inject launcher /'
  # Input to a frozen focused window raises an "Input dispatching timed out" ANR after about five seconds.
  (timeout 25 adb shell input tap 540 1400 >/dev/null 2>&1 &)
  sleep 1
  (timeout 25 adb shell input tap 540 1400 >/dev/null 2>&1 &)
  local i f
  for i in $(seq 1 90); do
    f="$(focus)"
    case "$f" in
      *"Application Not Responding"*) log "inject: prompt is up after about $((i * 2)) s: $f"; return 0 ;;
    esac
    sleep 2
  done
  log "inject: no prompt after 180 s: $(focus)"
  return 1
}

# Phase A: prompt up, capture WITHOUT the guard (the old behaviour).
INJECT_A=1; inject_anr && INJECT_A=0
instrument noguard -e micdropScratchNoGuard true

# Phase B: prompt up (forced again if it went away), capture WITH the guard.
INJECT_B=0
case "$(focus)" in
  *"Application Not Responding"*) log "phase B: the prompt from phase A is still up" ;;
  *) log "phase B: the prompt is gone, forcing it again"; INJECT_B=1; inject_anr && INJECT_B=0 ;;
esac
instrument guard

[ -n "${LAUNCHER_PID:-}" ] && adb shell "su 0 kill -CONT $LAUNCHER_PID" >/dev/null 2>&1 || true

rm -rf "$TMP/play-screenshots"; mkdir -p "$TMP/play-screenshots"
cp "$TMP/out-guard/"*.png "$TMP/play-screenshots/" 2>/dev/null || cp "$TMP/out-normal/"*.png "$TMP/play-screenshots/" 2>/dev/null || true

log "SUMMARY normal:  test=${TEST_RC[normal]} check=${CHECK_RC[normal]} ${CHECK_MSG[normal]}"
log "SUMMARY noguard: inject=$INJECT_A test=${TEST_RC[noguard]} check=${CHECK_RC[noguard]} ${CHECK_MSG[noguard]}"
log "SUMMARY guard:   inject=$INJECT_B test=${TEST_RC[guard]} check=${CHECK_RC[guard]} ${CHECK_MSG[guard]}"

ok=0
[ "${TEST_RC[normal]}" = 0 ] && [ "${CHECK_RC[normal]}" = 0 ] || ok=1
[ "$INJECT_A" = 0 ] && [ "${CHECK_RC[noguard]}" != 0 ] || ok=1
[ "${TEST_RC[guard]}" = 0 ] && [ "${CHECK_RC[guard]}" = 0 ] || ok=1
log "SUMMARY result: $([ $ok = 0 ] && echo 'as expected' || echo 'NOT as expected')"
exit $ok
