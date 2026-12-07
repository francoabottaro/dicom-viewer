#!/usr/bin/env python3
"""Linux/Xvfb: synthetic uniform slices, pixel-verified GUI navigation and idle CPU."""
import argparse
import json
import os
from pathlib import Path
import shutil
import statistics
import subprocess
import tempfile
import time
import sys
from common import write_report
import zipfile

import pydicom
from Xlib import X, display

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from qa.desktop import stop as stop_viewer


def corpus(root):
    root.mkdir()
    fixture = Path(__file__).resolve().parents[2] / "testdata/dicom/NATIVE8"
    for index in range(16):
        ds = pydicom.dcmread(fixture)
        ds.PatientName, ds.PatientID = "SINTETICO^NAVEGACION", "SYNTHETIC-NAV"
        ds.StudyInstanceUID, ds.SeriesInstanceUID = "2.25.19300", "2.25.19301"
        ds.SOPInstanceUID = ds.file_meta.MediaStorageSOPInstanceUID = f"2.25.{19400 + index}"
        ds.SOPClassUID = ds.file_meta.MediaStorageSOPClassUID = "1.2.840.10008.5.1.4.1.1.7"
        ds.FrameOfReferenceUID = "2.25.19302"
        ds.Modality, ds.ConversionType = "OT", "WSD"
        ds.Rows = ds.Columns = 256
        ds.BitsAllocated, ds.BitsStored, ds.HighBit, ds.PixelRepresentation = 8, 8, 7, 0
        ds.PhotometricInterpretation = "MONOCHROME2"
        ds.RescaleSlope, ds.RescaleIntercept, ds.RescaleType = 1, 0, "US"
        ds.WindowCenter, ds.WindowWidth, ds.VOILUTFunction = 128, 256, "LINEAR"
        ds.PixelSpacing, ds.ImageOrientationPatient = [1, 1], [1, 0, 0, 0, 1, 0]
        ds.ImagePositionPatient, ds.SliceThickness = [0, 0, index], 1
        ds.InstanceNumber = index + 1
        for tag in ("ModalityLUTSequence", "VOILUTSequence", "PresentationLUTSequence",
                    "PresentationLUTShape", "PixelPaddingValue", "PixelPaddingRangeLimit"):
            if tag in ds:
                del ds[tag]
        # LINEAR C128/W256 maps these unsigned samples to the same screen gray.
        ds.PixelData = bytes([16 + 12 * index]) * (256 * 256)
        pydicom.dcmwrite(root / f"IM{index:06}", ds, enforce_file_format=True)


def wait_for(check, child):
    stop = time.monotonic() + 30
    while time.monotonic() < stop:
        if child.poll() is not None:
            raise RuntimeError(f"viewer exited: {child.returncode}")
        value = check()
        if value:
            return value
        time.sleep(.002)
    raise TimeoutError("synthetic frame not displayed")


def run(viewer, origin, work, verify_continuity=False):
    exe = work / "viewer"
    shutil.copy2(viewer, exe)
    env = dict(os.environ, FYNE_PLATFORM="x11", FYNE_SCALE="1", LIBGL_ALWAYS_SOFTWARE="1")
    for key in ("XDG_CONFIG_HOME", "XDG_CACHE_HOME", "XDG_DATA_HOME"):
        path = work / key
        path.mkdir()
        env[key] = str(path)
    screen, window = display.Display(), None
    with tempfile.TemporaryFile() as log:
        start = time.monotonic()
        child = subprocess.Popen([str(exe), str(origin)], cwd="/", env=env, stdout=log, stderr=log)
        try:
            def visible():
                found = subprocess.run(["xdotool", "search", "--all", "--onlyvisible", "--maxdepth", "2",
                                        "--pid", str(child.pid), "--name", ".+"], stdout=subprocess.PIPE, timeout=5)
                if found.returncode not in (0, 1):
                    found.check_returncode()
                return found.stdout.splitlines()
            wid = wait_for(visible, child)[0].decode()
            window = screen.create_resource_object("window", int(wid))
            mapped = (time.monotonic() - start) * 1000

            def gray(value):
                data = window.get_image(570, 350, 8, 8, X.ZPixmap, 0xffffff).data
                return all(data[i:i+3] == bytes([value]) * 3 for i in range(0, len(data), 4))

            wait_for(lambda: gray(16), child)
            first = (time.monotonic() - start) * 1000
            subprocess.run(["xdotool", "windowfocus", wid, "mousemove", "--window", wid, "570", "350"], check=True, timeout=10)
            time.sleep(.5)
            proc = Path(f"/proc/{child.pid}")
            ticks = lambda: sum(map(int, (proc / "stat").read_text().split()[13:15]))
            before, idle_start = ticks(), time.monotonic()
            time.sleep(3)
            idle = (ticks() - before) / os.sysconf("SC_CLK_TCK") / (time.monotonic() - idle_start) * 100
            frames, times = list(range(1, 11)) + list(range(9, -1, -1)), []
            continuity_samples=0
            current = 0
            for index in frames:
                at = time.monotonic()
                # click's default delay is 100ms, which would hide real latency.
                button = "5" if index > current else "4"
                subprocess.run(["xdotool", "mousedown", button, "mouseup", button], check=True, timeout=10)
                if verify_continuity:
                    def displayed():
                        nonlocal continuity_samples
                        data=window.get_image(570,350,8,8,X.ZPixmap,0xffffff).data
                        old,new=bytes([16+12*current])*3,bytes([16+12*index])*3
                        continuity_samples+=1
                        pixels=[data[i:i+3] for i in range(0,len(data),4)]
                        if any(pixel not in (old,new) for pixel in pixels):
                            raise ValueError('Viewport blanked or displayed an unexpected intermediate frame')
                        return all(pixel==new for pixel in pixels)
                    wait_for(displayed,child)
                else:
                    wait_for(lambda: gray(16 + 12 * index), child)
                times.append((time.monotonic() - at) * 1000)
                current = index
            status = dict(line.split(":", 1) for line in (proc / "status").read_text().splitlines())
            return dict(MappedMS=mapped, FirstDisplayedMS=first, NavigationMedianMS=statistics.median(times),
                        NavigationMaxMS=max(times), IdleCPUOneCorePercent=idle, Samples=len(times),
                        RSSKiB=int(status["VmRSS"].split()[0]), PeakRSSKiB=int(status["VmHWM"].split()[0]),
                        ContinuityChecked=verify_continuity, ContinuitySamples=continuity_samples)
        finally:
            try:
                stop_viewer(child, locals().get('wid'))
            finally:
                screen.close()



def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("viewer", type=Path)
    parser.add_argument("--scratch-parent", type=Path)
    parser.add_argument("--runs", type=int, default=3)
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--verify-continuity", action="store_true", help="reject blank/unexpected pixels between consecutive frames")
    args = parser.parse_args()
    if args.runs < 1:
        parser.error("--runs must be positive")
    rows = []
    with tempfile.TemporaryDirectory(dir=args.scratch_parent) as tmp:
        root = Path(tmp)
        native = root / "DICOM"
        corpus(native)
        cases = [("native", native)]
        for name, method in (("Store", zipfile.ZIP_STORED), ("Deflate", zipfile.ZIP_DEFLATED)):
            archive = root / f"{name}.zip"
            with zipfile.ZipFile(archive, "w", compression=method) as out:
                for path in sorted(native.iterdir()):
                    out.write(path, "DICOM/" + path.name)
            cases.append((name, archive))
        for name, path in cases:
            for iteration in range(args.runs):
                work = root / f"{name}-{iteration}"
                work.mkdir()
                result = run(args.viewer.resolve(), path, work, args.verify_continuity)
                result.update(Source=name, Run=iteration+1)
                rows.append(result)
                print(json.dumps(result), flush=True)
    write_report(args.output, rows)


if __name__ == "__main__":
    main()
