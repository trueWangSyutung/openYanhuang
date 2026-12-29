#!/usr/bin/env python3
"""Create transparent YanHuang logo assets from the supplied raster artwork."""

from pathlib import Path
from PIL import Image, ImageDraw

SOURCE = Path.home() / ".qoder-cn/tmp/-Users-wxd2zrx-Desktop-----------Yanhuang/images/d89b4a82-b4dc-40c8-a30c-c81a4586188a/61c40b89-aab3-4138-a8cb-1ff594eb4ab0--0f6d2c2a-98a8-4b76-8a15-b8dfd6798ef8.png"
OUTPUT_DIR = Path("assets/logo")
SENTINEL = (255, 0, 255)


def flood_background(image: Image.Image) -> Image.Image:
    rgb = image.convert("RGB")
    width, height = rgb.size
    for x in range(0, width, 8):
        ImageDraw.floodfill(rgb, (x, 0), SENTINEL, thresh=25)
        ImageDraw.floodfill(rgb, (x, height - 1), SENTINEL, thresh=25)
    for y in range(0, height, 8):
        ImageDraw.floodfill(rgb, (0, y), SENTINEL, thresh=25)
        ImageDraw.floodfill(rgb, (width - 1, y), SENTINEL, thresh=25)

    rgba = rgb.convert("RGBA")
    pixels = rgba.load()
    for y in range(height):
        for x in range(width):
            if pixels[x, y][:3] == SENTINEL:
                pixels[x, y] = (0, 0, 0, 0)
    return rgba


def main():
    OUTPUT_DIR.mkdir(parents=True, exist_ok=True)
    source = Image.open(SOURCE)
    transparent = flood_background(source)
    bbox = transparent.getbbox()
    if bbox:
        transparent = transparent.crop(bbox)

    for size in (1024, 512, 256, 128, 64):
        resized = transparent.copy()
        resized.thumbnail((size, size), Image.Resampling.LANCZOS)
        canvas = Image.new("RGBA", (size, size), (0, 0, 0, 0))
        offset = ((size - resized.width) // 2, (size - resized.height) // 2)
        canvas.paste(resized, offset, resized)
        canvas.save(OUTPUT_DIR / f"yanhuang-logo-{size}.png")

    transparent.save(OUTPUT_DIR / "yanhuang-logo-transparent.png")
    white = Image.new("RGBA", transparent.size, (255, 255, 255, 255))
    white.paste(transparent, (0, 0), transparent)
    white.convert("RGB").save(OUTPUT_DIR / "yanhuang-logo-white-bg.png")
    print(f"Generated logo assets in {OUTPUT_DIR}")


if __name__ == "__main__":
    main()
