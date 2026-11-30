"""Scratch only: describe raw emulator screenshots in the job log (palette counts, ASCII view)."""
import pathlib
import sys

sys.path.insert(0, str(pathlib.Path(__file__).resolve().parent))
import play_store_screenshots as pss  # noqa: E402

RAMP = " .:-=+*#%@"


def describe(path, art):
    data = path.read_bytes()
    width, height, color_type, pixels = pss.decode_png_full(data)
    rgb = pss.rgba_to_opaque_rgb(width, height, pixels) if color_type == 6 else pixels
    total = slate = gold = light = 0
    hist = {}
    for y in range(0, height, 8):
        row = y * width * 3
        for x in range(0, width, 8):
            i = row + x * 3
            r, g, b = rgb[i], rgb[i + 1], rgb[i + 2]
            total += 1
            if 20 <= r <= 56 and 28 <= g <= 68 and 36 <= b <= 82:
                slate += 1
            if abs(r - 0xD4) <= 28 and abs(g - 0xAC) <= 28 and abs(b - 0x45) <= 28:
                gold += 1
            if r >= 170 and g >= 175 and b >= 180:
                light += 1
            key = (r >> 4, g >> 4, b >> 4)
            hist[key] = hist.get(key, 0) + 1
    verdict = "OK" if slate >= total * 0.30 else "LOW-SLATE"
    print(f"DIAG {path.name}: {len(data)} bytes {width}x{height} type={color_type} "
          f"slate={slate}/{total} gold={gold} light={light} {verdict}")
    top = sorted(hist.items(), key=lambda kv: -kv[1])[:8]
    print("DIAG   top colours (4 bits per channel): " + ", ".join(f"#{r:x}{g:x}{b:x}x{n}" for (r, g, b), n in top))
    if not art and verdict == "OK":
        return
    cols, rows = 72, 64
    cell_w, cell_h = width // cols, height // rows
    for ry in range(rows):
        line = []
        for cx in range(cols):
            acc = 0
            for dy in (cell_h // 4, cell_h // 2, 3 * cell_h // 4):
                for dx in (cell_w // 4, cell_w // 2, 3 * cell_w // 4):
                    i = ((ry * cell_h + dy) * width + (cx * cell_w + dx)) * 3
                    acc += (rgb[i] * 299 + rgb[i + 1] * 587 + rgb[i + 2] * 114) // 1000
            line.append(RAMP[min(len(RAMP) - 1, (acc // 9) * len(RAMP) // 256)])
        print("DIAG   |" + "".join(line) + "|")


def main():
    root = pathlib.Path(sys.argv[1])
    files = sorted(root.glob("*.png"))
    if not files:
        print("DIAG no raw screenshots were pulled")
        return
    for index, path in enumerate(files):
        describe(path, art=(index == 0))


if __name__ == "__main__":
    main()
