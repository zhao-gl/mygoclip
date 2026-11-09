"""Turn the app's icon artwork into every size the desktop asks for.

The source is a 1920px render: a dark rounded tile on a white sheet, with the
"mygoclip" wordmark inside the tile and a watermark in the sheet's lower right
corner. This script:

  1. crops to the tile (the only dark thing in the picture), which also leaves
     the watermark behind;
  2. cuts the white sheet around the tile's rounded corners to alpha and
     unblends that edge, so the icon has no light fringe on a dark background;
  3. writes, for small sizes only, a copy with the wordmark painted out: at
     16–48px the letters turn into a grey smudge, while the mint glyph still
     reads.

Outputs, all square RGBA PNG unless noted:

    assets/icon.png      512px, window icon (wordmark out: Windows draws it
                         at 16–48px, where the letters are a smudge)
    assets/icon-256.png  256px with the wordmark, the base of the .ico
    assets/icon.ico      Windows icon, 16–256px (wordmark dropped below 64px)
    assets/tray.png      32px, notification area
    assets/logo.png      64px, title bar where it shows at 20px
    assets/icon.icns     macOS icon, 16-512pt, for the .app bundle

Run: python3 tools/make-icon.py <source.jpg>
"""

import io
import struct
import sys
from collections import deque
from pathlib import Path

from PIL import Image

ROOT = Path(__file__).resolve().parent.parent


def luma(px):
    return (px[0] * 299 + px[1] * 587 + px[2] * 114) // 1000


def tile_box(img):
    """The dark tile's bounding box: the watermark is far too light to count."""
    w, h = img.size
    px = img.load()
    left, top, right, bottom = w, h, 0, 0
    for y in range(0, h, 2):
        for x in range(0, w, 2):
            if luma(px[x, y]) < 130:
                left, top = min(left, x), min(top, y)
                right, bottom = max(right, x), max(bottom, y)
    return left, top, right + 2, bottom + 2


def is_sheet(px):
    """The white sheet: bright and neutral."""
    return min(px[:3]) >= 200 and max(px[:3]) - min(px[:3]) <= 16


def cut_sheet(img):
    """Clear the sheet outside the rounded tile, with a clean edge."""
    w, h = img.size
    px = img.load()
    seen = bytearray(w * h)
    queue = deque()

    for x in range(w):
        for y in (0, h - 1):
            if not seen[y * w + x] and is_sheet(px[x, y]):
                seen[y * w + x] = 1
                queue.append((x, y))
    for y in range(h):
        for x in (0, w - 1):
            if not seen[y * w + x] and is_sheet(px[x, y]):
                seen[y * w + x] = 1
                queue.append((x, y))

    while queue:
        x, y = queue.popleft()
        px[x, y] = px[x, y][:3] + (0,)
        for nx, ny in ((x + 1, y), (x - 1, y), (x, y + 1), (x, y - 1)):
            if 0 <= nx < w and 0 <= ny < h and not seen[ny * w + nx]:
                if is_sheet(px[nx, ny]):
                    seen[ny * w + nx] = 1
                    queue.append((nx, ny))

    # The rounded edge is a blend of tile and sheet. Work out how much tile is
    # in each edge pixel and put the tile colour back on transparency, or the
    # corner keeps a white halo once the icon sits on a dark taskbar.
    edge = []
    for y in range(h):
        for x in range(w):
            if px[x, y][3] != 255:
                continue
            for nx, ny in ((x + 1, y), (x - 1, y), (x, y + 1), (x, y - 1)):
                if 0 <= nx < w and 0 <= ny < h and px[nx, ny][3] == 0:
                    edge.append((x, y))
                    break
    for x, y in edge:
        r, g, b, _ = px[x, y]
        # The tile next to the edge is very dark; the sheet is white.
        tile_l = 26
        a = (255 - luma((r, g, b))) / max(1, 255 - tile_l)
        a = min(1.0, max(0.0, a))
        if a <= 0.02:
            px[x, y] = (0, 0, 0, 0)
            continue
        # Unblend: the stored colour is a mix of tile and white.
        rr = max(0, min(255, round((r - (1 - a) * 255) / a)))
        gg = max(0, min(255, round((g - (1 - a) * 255) / a)))
        bb = max(0, min(255, round((b - (1 - a) * 255) / a)))
        px[x, y] = (rr, gg, bb, round(a * 255))
    return img


def flatten_background(img, top_luma=9, bottom_luma=27):
    """Take the pale haze out of the tile's lower half.

    The artwork fades from near-black at the top to a light slate at the
    bottom, which on a dark desktop reads as a white smudge rather than part of
    the tile. Each row's own level is measured (the median, so the glyph does
    not skew it), smoothed, and pulled onto a much shallower ramp. Pixels that
    are mint (the glyph and the glow right around it) or clearly brighter than
    their row (the wordmark) keep their value, so the strokes stay neon and the
    letters stay white instead of both being dragged down with the background.
    """
    w, h = img.size
    px = img.load()

    levels = []
    for y in range(h):
        row = sorted(luma(px[x, y]) for x in range(w) if px[x, y][3] > 200)
        levels.append(row[len(row) // 2] if row else 0)

    # Smooth the measured level, or the gain would step from row to row and
    # the tile would show faint scan lines.
    radius = max(1, h // 40)
    smooth = []
    for y in range(h):
        near = [v for v in levels[max(0, y - radius):y + radius + 1] if v]
        smooth.append(sum(near) / len(near) if near else 0)

    for y in range(h):
        bg = smooth[y]
        if bg < 1:
            continue
        target = top_luma + (bottom_luma - top_luma) * (y / max(1, h - 1))
        gain = min(1.0, target / bg)
        for x in range(w):
            r, g, b, a = px[x, y]
            if a < 8:
                continue
            # The strokes are strongly cyan; the haze at the bottom is nearly
            # neutral grey, so saturation separates them cleanly.
            mint = min(1.0, max(0.0, (max(r, g, b) - min(r, g, b) - 70) / 50))
            # The wordmark is white on that haze: keep it white.
            text = min(1.0, max(0.0, (luma((r, g, b)) - 150) / 30))
            keep = max(mint, text)
            # keep=1 leaves the pixel alone; keep=0 gives it the row's gain.
            k = 1 - (1 - keep) * (1 - gain)
            px[x, y] = (round(r * k), round(g * k), round(b * k), a)
    return img


def square(img, pad_ratio=0.02):
    """Centre the artwork on a square canvas, with a little air around it."""
    bbox = img.getbbox()
    art = img.crop(bbox)
    side = max(art.size)
    pad = round(side * pad_ratio)
    canvas = Image.new("RGBA", (side + pad * 2, side + pad * 2), (0, 0, 0, 0))
    canvas.paste(art, (pad + (side - art.width) // 2, pad + (side - art.height) // 2), art)
    return canvas


def wordmark_box(img):
    """Where the "mygoclip" letters sit: bright, low, away from the side walls."""
    w, h = img.size
    px = img.load()
    left, top, right, bottom = w, h, 0, 0
    for y in range(int(h * 0.72), int(h * 0.95)):
        for x in range(int(w * 0.16), int(w * 0.84)):
            if px[x, y][3] < 200 or luma(px[x, y]) <= 105:
                continue
            left, top = min(left, x), min(top, y)
            right, bottom = max(right, x), max(bottom, y)
    if right <= left:
        return None
    return left, top, right + 1, bottom + 1


def without_wordmark(img):
    """Paint the letters out, keeping the tile's gradient.

    The tile fades top to bottom, so each column is restored by interpolating
    between the untouched rows just above and just below the letters. Filling
    per row instead (left margin to right margin) leaves faint seams where the
    filled band meets the rest of the tile.
    """
    box = wordmark_box(img)
    if box is None:
        return img
    w, h = img.size
    px = img.load()
    left, top, right, bottom = box
    x0, x1 = max(1, left - 6), min(w - 2, right + 6)
    y0, y1 = max(1, top - 4), min(h - 2, bottom + 4)
    above, below = y0 - 1, y1 + 1
    for x in range(x0, x1 + 1):
        c0 = px[x, above]
        c1 = px[x, below]
        for y in range(y0, y1 + 1):
            t = (y - above) / (below - above)
            px[x, y] = (
                round(c0[0] + (c1[0] - c0[0]) * t),
                round(c0[1] + (c1[1] - c0[1]) * t),
                round(c0[2] + (c1[2] - c0[2]) * t),
                255,
            )
    return img


def resize(img, size):
    return img.resize((size, size), Image.LANCZOS)


def write_ico(path, images):
    """A multi-image .ico, keeping a different bitmap for each size.

    Pillow's own writer scales one bitmap, which would put the wordmark back
    into the 16px entry.
    """
    # Ascending sizes, the order the shell expects to find them in.
    images = sorted(images, key=lambda item: item[0])
    entries, blobs = b"", b""
    offset = 6 + 16 * len(images)
    for size, img in images:
        buf = io.BytesIO()
        img.save(buf, format="PNG", optimize=True)
        data = buf.getvalue()
        dim = 0 if size >= 256 else size  # 0 means 256 in the directory
        entries += struct.pack("<BBBBHHII", dim, dim, 0, 0, 1, 32, len(data), offset)
        offset += len(data)
        blobs += data
    path.write_bytes(struct.pack("<HHH", 0, 1, len(images)) + entries + blobs)


def write_icns(path, images):
    """A macOS .icns: a header, then one PNG chunk per type."""
    chunks = b""
    for kind, img in images:
        buf = io.BytesIO()
        img.save(buf, format="PNG", optimize=True)
        data = buf.getvalue()
        chunks += kind.encode("ascii") + struct.pack(">I", len(data) + 8) + data
    path.write_bytes(b"icns" + struct.pack(">I", len(chunks) + 8) + chunks)


def main():
    src = Path(sys.argv[1] if len(sys.argv) > 1 else ROOT / "assets" / "icon-source.png")
    sheet = Image.open(src).convert("RGBA")
    tile = flatten_background(cut_sheet(sheet.crop(tile_box(sheet))))
    art = square(tile)
    plain = without_wordmark(art.copy())

    out = ROOT / "assets"
    out.mkdir(exist_ok=True)

    # The window icon is drawn at 16–48px, so it takes the version without the
    # wordmark; the 256px entry is big enough to keep the artwork whole.
    resize(plain, 512).save(out / "icon.png")
    art_256 = resize(art, 256)
    art_256.save(out / "icon-256.png")

    # Large entries keep the artwork whole; below 64px the wordmark is a smudge,
    # so those entries use the version with the letters painted out.
    ico = [(256, art_256), (128, resize(art, 128)), (64, resize(art, 64))]
    ico += [(s, resize(plain, s)) for s in (48, 32, 24, 16)]
    write_ico(out / "icon.ico", ico)

    resize(plain, 32).save(out / "tray.png")
    resize(plain, 64).save(out / "logo.png")

    # macOS asks for a range of point sizes; the small ones use the same
    # wordmark-free art as the tray.
    write_icns(out / "icon.icns", [
        ("ic11", resize(plain, 32)),
        ("ic12", resize(plain, 64)),
        ("ic07", resize(art, 128)),
        ("ic13", resize(art, 256)),
        ("ic08", resize(art, 256)),
        ("ic09", resize(art, 512)),
        ("ic14", resize(art, 512)),
        ("ic10", resize(art, 1024)),
    ])
    print("wrote", sorted(p.name for p in out.iterdir() if p.suffix in {".png", ".ico"}))


if __name__ == "__main__":
    main()
