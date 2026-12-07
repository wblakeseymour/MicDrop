#!/usr/bin/env bash
# SPDX-License-Identifier: MPL-2.0
# SCRATCH ONLY, never for a pull request: one capture on a freshly booted emulator with a
# chosen way of sending the status-bar demo commands, then a look at the status bar.
set -uo pipefail

VARIANT="${1:-new}"
BOOT="${2:-boot}"
TMP="${RUNNER_TEMP:-/tmp}"
log() { echo "[scratch] $BOOT $VARIANT: $*"; }

adb wait-for-device
adb shell wm size 1080x1920
adb shell wm density 420
adb shell settings put system accelerometer_rotation 0
adb shell settings put system user_rotation 0
adb shell input keyevent KEYCODE_WAKEUP
adb shell wm dismiss-keyguard
adb shell rm -rf /data/local/tmp/micdrop-screenshots
adb shell mkdir -p /data/local/tmp/micdrop-screenshots
adb logcat -c >/dev/null 2>&1 || true

./gradlew --no-daemon \
  -PmicdropEmulatorScreenshots=true \
  :app:connectedDebugAndroidTest \
  -Pandroid.testInstrumentationRunnerArguments.class=com.maskarauder.micdrop.PlayStoreScreenshotsTest \
  -Pandroid.testInstrumentationRunnerArguments.micdropScreenshots=true \
  -Pandroid.testInstrumentationRunnerArguments.micdropScratchDemo="$VARIANT"
log "gradle exit $?"
adb logcat -d -s PlayStoreScreenshots:V 2>/dev/null | grep -v '^-----' | tail -n 70 | cut -c1-420 | sed "s/^/[scratch] $BOOT $VARIANT logcat: /"

RAW="$TMP/raw-$BOOT"; OUT="$TMP/out-$BOOT"
rm -rf "$RAW" "$OUT"; mkdir -p "$RAW" "$OUT"
adb pull /data/local/tmp/micdrop-screenshots/. "$RAW/" >"$TMP/pull-$BOOT.log" 2>&1 \
  || log "adb pull failed: $(tail -n 3 "$TMP/pull-$BOOT.log" | tr '\n' ' ')"
log "pulled: $(ls "$RAW" | tr '\n' ' ') | on device: $(adb shell ls -la /data/local/tmp/micdrop-screenshots 2>&1 | tr '\n' ' ' | cut -c1-300)"
log "check: $(python3 ../../tools/play_store_screenshots.py normalize "$RAW" "$OUT" 2>&1 | tr '\n' ' ')"

python3 - "$RAW" "$BOOT" "$VARIANT" <<'PY'
import base64, hashlib, sys
from pathlib import Path
sys.path.insert(0, str(Path("../../tools").resolve()))
import play_store_screenshots as p
import generate_apple_icons as icons
raw, boot, variant = Path(sys.argv[1]), sys.argv[2], sys.argv[3]
ROWS = 63  # status bar: 24 dp at density 420
for name in p.EXPECTED_SCREENSHOTS:
    f = raw / name
    if not f.is_file():
        print(f"[scratch] {boot} {variant}: {name} missing"); continue
    w, h, ct, px = p.decode_png_full(f.read_bytes())
    bpp = 4 if ct == 6 else 3
    strip = bytearray()
    for y in range(ROWS):
        for x in range(w):
            strip += px[(y * w + x) * bpp:(y * w + x) * bpp + 3]
    digest = hashlib.sha256(bytes(strip)).hexdigest()[:12]
    # Left third holds the clock, right third the icons.
    left = hashlib.sha256(bytes(strip[i] for y in range(ROWS) for i in range((y * w) * 3, (y * w + 360) * 3))).hexdigest()[:8]
    right = hashlib.sha256(bytes(strip[i] for y in range(ROWS) for i in range((y * w + 720) * 3, (y * w + w) * 3))).hexdigest()[:8]
    print(f"[scratch] {boot} {variant}: {name} statusbar={digest} clock-side={left} icon-side={right}")
    if name.startswith("01"):
        data = base64.b64encode(icons.encode_png(w, ROWS, bytes(strip), rgba=False)).decode()
        for i in range(0, len(data), 3000):
            print(f"[scratch-img {boot}-{variant}] {data[i:i + 3000]}")
        print(f"[scratch-img {boot}-{variant}] END {w}x{ROWS}")
PY
exit 0
