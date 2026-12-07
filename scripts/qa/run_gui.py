#!/usr/bin/env python3
"""Run owned-viewer smoke/stress checks on a private X11 display (REQ-022/026/040)."""
import argparse
import json
import os
from pathlib import Path
import subprocess
import shutil
import tempfile
import time
from desktop import (click, find_window, geometry, key, open_folder, run, stop,
                     viewer_windows, wait_for, welcome_size)
from frame import contains_phantom, read_rgb

ROOT = Path(__file__).resolve().parents[2]


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    modes = parser.add_subparsers(dest='mode', required=True)
    library = modes.add_parser('library')
    library.add_argument('output', type=Path)
    library.add_argument('command', nargs=argparse.REMAINDER)
    smoke = modes.add_parser('smoke')
    smoke.add_argument('command', nargs=argparse.REMAINDER)
    stress_parser = modes.add_parser('stress')
    stress_parser.add_argument('viewer', type=Path)
    stress_parser.add_argument('fixtures', type=Path)
    args = parser.parse_args()
    command = args.command if args.mode != 'stress' else [str(args.viewer.resolve()), str(args.fixtures.resolve())]
    if not command:
        parser.error('Provide the viewer command, with absolute executable/fixture paths')
    previous = viewer_windows()
    if previous:
        parser.error('Use a private Xvfb display without existing windows')
    if args.mode == 'library':
        args.output = args.output.resolve()
    with tempfile.TemporaryDirectory(prefix='dicom-qa-') as directory:
        scratch = Path(directory)
        env = dict(os.environ, FYNE_PLATFORM='x11', FYNE_SCALE='1')
        for name in ('XDG_CONFIG_HOME','XDG_DATA_HOME','XDG_CACHE_HOME'):
            env[name] = str(scratch/name)
        with (scratch/'viewer.log').open('w') as log:
            process = subprocess.Popen(command, cwd='/', env=env, stdout=log, stderr=log)
            window = None
            try:
                window = find_window(process, previous, wine=Path(command[0]).name.startswith('wine'))
                if args.mode == 'library':
                    empty = scratch/'open-empty';empty.mkdir()
                    folder = str(empty)
                    if Path(command[0]).name.startswith('wine'):
                        folder = 'Z:'+folder
                    if welcome_size(geometry(window)):
                        open_folder(window, folder, verified=Path(command[0]).name.startswith('wine'))
                    expected = json.loads((ROOT/'testdata/dicom/expected.json').read_text())['NATIVE8']['gray']
                    last_click = 0
                    def displayed():
                        nonlocal last_click
                        run('import', '-window', window, args.output)
                        rgb,w,h = read_rgb(args.output)
                        if contains_phantom(rgb,w,h,expected):
                            return True
                        if time.monotonic()-last_click >= 1:
                            click(window,130,210)
                            last_click=time.monotonic()
                        return False
                    wait_for(displayed,process,'NATIVE8 in clinical viewport',seconds=45,interval=.2)
                    print(f'Fantoma NATIVE8 verificado en viewport: {expected}')
                elif args.mode == 'stress':
                    from stress import stress
                    stress(window,process,args.fixtures.resolve(),scratch)
                else:
                    key(window,'4','i','2','f','f')
                    wait_for(lambda: geometry(window)[0]>=960,process,'responsive viewer')
                    print('Visor abierto y receptivo')
            except Exception:
                diagnostics = os.environ.get('DICOM_QA_FAILURE_DIR')
                if diagnostics:
                    destination = Path(diagnostics).resolve()
                    destination.mkdir(parents=True, exist_ok=True)
                    log.flush()
                    shutil.copytree(scratch, destination, dirs_exist_ok=True)
                raise
            finally:
                stop(process,window)


if __name__ == '__main__':
    main()
