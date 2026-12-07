#!/usr/bin/env python3
"""REQ-026/040: verify NATIVE8 in the viewport of an unscaled desktop screenshot."""
import argparse
import json
from pathlib import Path
from frame import contains_phantom, read_rgb


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('screenshot', type=Path)
    parser.add_argument('--viewport', nargs=4, type=int, metavar=('X', 'Y', 'W', 'H'))
    args = parser.parse_args()
    expected = json.loads((Path(__file__).resolve().parents[2] / 'testdata/dicom/expected.json').read_text())['NATIVE8']['gray']
    try:
        rgb, width, height = read_rgb(args.screenshot)
        if not contains_phantom(rgb, width, height, expected, args.viewport):
            parser.exit(1, 'NATIVE8 was not found in the clinical viewport\n')
    except (OSError, ValueError, RuntimeError) as error:
        parser.exit(1, f'{error}\n')
    print(f'Fantoma 4 × 2 verificado en viewport de {width} × {height}: {expected}')


if __name__ == '__main__':
    main()
