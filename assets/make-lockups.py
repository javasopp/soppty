"""Derives the application's own assets from the icon set.

assets/icon.png is the icon itself; the two lockups beside it are that icon's
mark with the word beside it, for the sidebar header, and icon-tile.png is the
same mark at the size the About page paints it. Run with the icon folder the
designer exported:

    py make-lockups.py C:\\Users\\me\\Desktop\\soppty-icon
"""

import os
import sys

import numpy as np
from PIL import Image, ImageDraw, ImageFont


def premultiply(image):
    """Viva's bitmaps are premultiplied: colour times alpha, per channel."""
    data = np.asarray(image, dtype=np.uint16).copy()
    alpha = data[..., 3:4]
    data[..., :3] = (data[..., :3] * alpha) // 255
    return Image.fromarray(data.astype(np.uint8), "RGBA")


def font(size):
    for name in ("seguisb.ttf", "segoeuib.ttf", "arialbd.ttf"):
        path = os.path.join(r"C:\Windows\Fonts", name)
        if os.path.exists(path):
            return ImageFont.truetype(path, size)
    raise SystemExit("no bold font")


def lockup(mark, rgb, path, scale=1, alpha="premultiplied"):
    """The mark beside the word, drawn at four times the size it is painted.

    The window's own lockups are premultiplied, which is what Viva's bitmaps are;
    the two a README shows are straight alpha, because a browser reads a PNG's
    colour and alpha the way PNG says to and would darken a premultiplied one.
    """
    width, height = 552 * scale, 144 * scale
    word = "soppty"
    mark_side, gap, pad = 104 * scale, 20 * scale, 12 * scale
    size = 96 * scale
    while size > 40:
        face = font(size)
        box = face.getbbox(word)
        if mark_side + gap + (box[2] - box[0]) <= width - 2 * pad:
            break
        size -= 2
    face = font(size)
    x0, y0, x1, y1 = face.getbbox(word)
    total = mark_side + gap + (x1 - x0)
    left = (width - total) // 2
    canvas = Image.new("RGBA", (width, height), (0, 0, 0, 0))
    draw = ImageDraw.Draw(canvas)
    tile = mark.resize((mark_side, mark_side), Image.LANCZOS)
    canvas.alpha_composite(tile, (left, (height - mark_side) // 2))
    draw.text((left + mark_side + gap - x0, (height - (y1 - y0)) // 2 - y0), word, font=face, fill=rgb)
    if alpha == "premultiplied":
        canvas = premultiply(canvas)
    canvas.save(path)


def main(source):
    out = os.path.dirname(os.path.abspath(__file__))
    dark = Image.open(os.path.join(source, "png", "soppty-1024.png")).convert("RGBA")
    light = Image.open(os.path.join(source, "png", "soppty-light-1024.png")).convert("RGBA")

    dark.save(os.path.join(out, "icon.png"))
    dark.resize((104, 104), Image.LANCZOS).save(os.path.join(out, "icon-tile.png"))
    lockup(dark, (232, 234, 237), os.path.join(out, "lockup-dark.png"))
    lockup(light, (27, 29, 34), os.path.join(out, "lockup-light.png"))
    # What the READMEs show: twice the size, straight alpha, one per theme, so a
    # light page gets dark ink and a dark page gets light ink.
    lockup(dark, (232, 234, 237), os.path.join(out, "readme-dark.png"), scale=2, alpha="straight")
    lockup(light, (27, 29, 34), os.path.join(out, "readme-light.png"), scale=2, alpha="straight")

    for name in ("icon.png", "icon-tile.png", "lockup-dark.png", "lockup-light.png",
                 "readme-dark.png", "readme-light.png"):
        image = Image.open(os.path.join(out, name))
        print(f"{name:18s} {image.size} {image.mode} {os.path.getsize(os.path.join(out, name))} bytes")


if __name__ == "__main__":
    main(sys.argv[1])
