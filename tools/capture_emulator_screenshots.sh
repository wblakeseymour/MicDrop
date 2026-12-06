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
    (raw / (name + ".px")).write_bytes(px)
    (raw / (name + ".dim")).write_text(f"{w} {h} {bpp}")
    at = lambda x, y: tuple(px[(y * w + x) * bpp:(y * w + x) * bpp + 3])
    slate = sum(1 for y in range(0, h, 8) for x in range(0, w, 8)
                if 20 <= px[(y*w+x)*bpp] <= 56 and 28 <= px[(y*w+x)*bpp+1] <= 68 and 36 <= px[(y*w+x)*bpp+2] <= 82)
    print(f"[scratch] {label} pixels: {name} {w}x{h} corner={at(20, 90)} left-mid={at(15, 1000)} centre={at(540, 1000)} slate={slate}/{(h // 8) * (w // 8)}")
PY
}

compare() { # labelA labelB
  python3 - "$TMP/raw-$1" "$TMP/raw-$2" "$1" "$2" <<'PY'
import sys
from pathlib import Path
a, b, la, lb = Path(sys.argv[1]), Path(sys.argv[2]), sys.argv[3], sys.argv[4]
for name in ("01-connection-setup.png", "02-connected-audio-output.png", "03-microphone-controls.png", "04-diagnostics-local-test.png"):
    fa, fb = a / (name + ".px"), b / (name + ".px")
    if not (fa.is_file() and fb.is_file()):
        print(f"[scratch] diff {la} vs {lb}: {name} missing"); continue
    w, h, bpp = map(int, (a / (name + ".dim")).read_text().split())
    pa, pb = fa.read_bytes(), fb.read_bytes()
    if pa == pb:
        print(f"[scratch] diff {la} vs {lb}: {name} identical"); continue
    n = 0; x0 = y0 = 10**9; x1 = y1 = -1
    row = w * bpp
    for y in range(h):
        ra, rb = pa[y * row:(y + 1) * row], pb[y * row:(y + 1) * row]
        if ra == rb: continue
        for x in range(w):
            if ra[x * bpp:(x + 1) * bpp] != rb[x * bpp:(x + 1) * bpp]:
                n += 1; x0 = min(x0, x); x1 = max(x1, x); y0 = min(y0, y); y1 = max(y1, y)
    print(f"[scratch] diff {la} vs {lb}: {name} {n} pixels differ, within x {x0}..{x1}, y {y0}..{y1}")
PY
}


# The later phases run the instrumentation directly, so nothing is installed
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
  tr -d '\r' < "$TMP/instrument-$label.txt" | grep -v '^$' | head -n 14 | cut -c1-600 | sed "s/^/[scratch] $label instrument: /"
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

# Phases P1 and P2: no prompt, guard on, first and second run after a fresh install.
instrument plain1
instrument plain2

thaw() { # brings the launcher back and waits for the home screen without a prompt
  [ -n "${LAUNCHER_PID:-}" ] && adb shell "su 0 kill -CONT $LAUNCHER_PID" >/dev/null 2>&1 || true
  local i f
  for i in $(seq 1 30); do
    sleep 2
    adb shell input keyevent KEYCODE_HOME >/dev/null 2>&1
    f="$(focus)"
    case "$f" in
      *"Application Not Responding"*) ;;
      *"mCurrentFocus="*"NexusLauncherActivity"*) log "thaw: home is back after about $((i * 2)) s"; return 0 ;;
    esac
  done
  log "thaw: home did not come back: $(focus)"
  return 1
}

# Phase B: prompt up, FIRST launch after the freeze, capture WITH the guard.
INJECT_B=1; inject_anr && INJECT_B=0
instrument guard
NOW_PID="$(adb shell pidof com.google.android.apps.nexuslauncher | tr -d '\r' | awk '{print $1}')"
log "guard: launcher pid before=${LAUNCHER_PID:-none} after=${NOW_PID:-none} ($([ "${LAUNCHER_PID:-x}" = "${NOW_PID:-y}" ] && echo 'same process, still alive' || echo 'DIFFERENT process'))"
thaw
sleep 5

# Phase A: prompt up again, first launch after the second freeze, capture WITHOUT the guard (the old behaviour).
INJECT_A=1; inject_anr && INJECT_A=0
instrument noguard -e micdropScratchNoGuard true
thaw
sleep 5
log "before the shade phase: $(focus)"

# Phase S: a system window the broadcast can close (the notification shade) opens mid-run.
(
  for _ in $(seq 1 300); do
    if adb shell ls /data/local/tmp/micdrop-screenshots/01-connection-setup.png >/dev/null 2>&1; then
      adb shell cmd statusbar expand-notifications >/dev/null 2>&1
      break
    fi
    sleep 0.1
  done
) &
SHADE=$!
instrument shade
wait "$SHADE" 2>/dev/null || true
adb shell cmd statusbar collapse >/dev/null 2>&1 || true

# Phase C: a window the guard cannot close (another app's activity) arrives mid-run.
(
  for _ in $(seq 1 300); do
    if adb shell ls /data/local/tmp/micdrop-screenshots/01-connection-setup.png >/dev/null 2>&1; then
      adb shell am start -a android.settings.SETTINGS >/dev/null 2>&1
      break
    fi
    sleep 0.1
  done
) &
STARTER=$!
instrument blocked
wait "$STARTER" 2>/dev/null || true
adb shell am force-stop com.android.settings >/dev/null 2>&1 || true
adb shell input keyevent KEYCODE_HOME

compare plain1 plain2
compare plain2 guard
compare plain2 shade

python3 - "$TMP" <<'PY'
import base64, sys
from pathlib import Path
sys.path.insert(0, str(Path("../../tools").resolve()))
import generate_apple_icons as icons
tmp = Path(sys.argv[1])
name = "01-connection-setup.png"
def load(label):
    d = tmp / f"raw-{label}"
    w, h, bpp = map(int, (d / (name + ".dim")).read_text().split())
    return w, h, bpp, (d / (name + ".px")).read_bytes()
def emit(tag, w, h, rgb):
    data = base64.b64encode(icons.encode_png(w, h, bytes(rgb), rgba=False)).decode()
    for i in range(0, len(data), 3000):
        print(f"[scratch-img {tag}] {data[i:i + 3000]}")
    print(f"[scratch-img {tag}] END {w}x{h}")
for label in ("plain2", "guard", "shade"):
    try:
        w, h, bpp, px = load(label)
    except OSError as e:
        print(f"[scratch] image {label}: {e}"); continue
    at = lambda x, y: tuple(px[(y * w + x) * bpp:(y * w + x) * bpp + 3])
    print(f"[scratch] buttons {label}: reconnect-centre={at(286, 1752)} reconnect-edge={at(60, 1712)} stop-centre={at(794, 1752)} stop-edge={at(570, 1712)} between={at(540, 1752)} above={at(540, 1695)} below={at(540, 1840)} handle={at(540, 1889)}")
    small = bytearray()
    for y in range(0, h, 3):
        for x in range(0, w, 3):
            small += px[(y * w + x) * bpp:(y * w + x) * bpp + 3]
    emit(f"{label}-small", len(range(0, w, 3)), len(range(0, h, 3)), small)
    band = bytearray()
    for y in range(1660, 1920):
        for x in range(0, w):
            band += px[(y * w + x) * bpp:(y * w + x) * bpp + 3]
    emit(f"{label}-band", w, 260, band)
PY

rm -rf "$TMP/play-screenshots"; mkdir -p "$TMP/play-screenshots"
cp "$TMP/out-guard/"*.png "$TMP/play-screenshots/" 2>/dev/null || cp "$TMP/out-plain2/"*.png "$TMP/play-screenshots/" 2>/dev/null || true

for label in plain1 plain2 shade; do
  log "SUMMARY $label: test=${TEST_RC[$label]} check=${CHECK_RC[$label]} ${CHECK_MSG[$label]}"
done
log "SUMMARY noguard: inject=$INJECT_A test=${TEST_RC[noguard]} check=${CHECK_RC[noguard]} ${CHECK_MSG[noguard]}"
log "SUMMARY guard:   inject=$INJECT_B test=${TEST_RC[guard]} check=${CHECK_RC[guard]} ${CHECK_MSG[guard]}"
BLOCKED_MSG="$(tr -d '\r' < "$TMP/instrument-blocked.txt" | grep -m1 -E 'AssertionError|did not become ready' | cut -c1-500)"
log "SUMMARY blocked: test=${TEST_RC[blocked]} $BLOCKED_MSG"

ok=0
for label in plain1 plain2 guard shade; do
  [ "${TEST_RC[$label]}" = 0 ] && [ "${CHECK_RC[$label]}" = 0 ] || ok=1
done
[ "$INJECT_A" = 0 ] && [ "${CHECK_RC[noguard]}" != 0 ] || ok=1
[ "${TEST_RC[blocked]}" = 1 ] && case "$BLOCKED_MSG" in *"Another window still covers MicDrop"*) true ;; *) false ;; esac || ok=1
log "SUMMARY result: $([ $ok = 0 ] && echo 'as expected' || echo 'NOT as expected')"
exit $ok
