"""Pixel oracles scoped to the clinical viewport, excluding sidebar and filmstrip."""
import itertools
from pathlib import Path
import shutil
import subprocess


def viewport(width, height):
    """Conservative interior for a fresh desktop at FYNE_SCALE=1.

    Sidebars occupy the left ~28% and right 90px. The crop deliberately
    excludes their cards, tabs, toolbar and footer. Unsupported tiny windows
    fail instead of falling back to a search over the entire screenshot.
    """
    if width < 960 or height < 640:
        raise ValueError('Desktop screenshot must be at least 960x640 at FYNE_SCALE=1')
    left, top = width // 3, height // 4
    return left, top, width - left - 100, height - top - 64


def read_rgb(path):
    tool = shutil.which('magick') or shutil.which('convert')
    if not tool:
        raise RuntimeError('ImageMagick magick or convert is required')
    ppm = subprocess.check_output([tool, str(path), '-strip', '-depth', '8', 'ppm:-'], timeout=10)
    magic, dimensions, depth, rgb = ppm.split(b'\n', 3)
    width, height = map(int, dimensions.split())
    if magic != b'P6' or depth != b'255' or len(rgb) != width * height * 3:
        raise ValueError('Invalid RGB screenshot')
    return rgb, width, height


def contains_phantom(rgb, width, height, expected, region=None):
    if len(rgb) != width * height * 3 or len(expected) != 8:
        raise ValueError('Invalid image/oracle dimensions')
    left, top, w, h = region if region is not None else viewport(width, height)
    if min(left, top) < 0 or min(w, h) <= 0 or left + w > width or top + h > height:
        raise ValueError('Viewport is outside the screenshot')
    stride = width * 3

    def matches(xs, y, values):
        if y < top or y >= top + h:
            return False
        return all(rgb[y * stride + x * 3:y * stride + x * 3 + 3] == bytes([v]) * 3
                   for x, v in zip(xs, values))

    for y in range(top, top + h):
        row = rgb[y * stride + left * 3:y * stride + (left + w) * 3:3]
        runs, start = [], left
        for value, group in itertools.groupby(row):
            count = sum(1 for _ in group)
            runs.append((value, start, count))
            start += count
        for i in range(len(runs) - 3):
            cells = runs[i:i + 4]
            if [c[0] for c in cells] != expected[4:]:
                continue
            widths = [c[2] for c in cells]
            side = min(widths)
            # A sidebar card is at most 180px wide: require a complete pattern
            # wider than that as well as a viewport-only region (REQ-026/040).
            if side < 49 or max(widths) > side + 3:
                continue
            xs = [x + size // 2 for _, x, size in cells]
            if matches(xs, y - side, expected[:4]) and matches(xs, y, expected[4:]):
                return True
    return False
