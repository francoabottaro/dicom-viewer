"""Measure a delivered Linux viewer on synthetic libraries in a private 1024x768 Xvfb."""
import argparse
import csv
import json
import os
from pathlib import Path
import random
import shutil
import struct
import subprocess
import sys
import tempfile
import time

import pydicom
from Xlib import X, display

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from qa.desktop import welcome_size, open_folder, search, stop as stop_viewer
from qa.frame import contains_phantom

ROOT = Path(__file__).resolve().parents[2]
FIXTURES = ROOT / "testdata/dicom"
GRAY = json.loads((FIXTURES / "expected.json").read_text())["NATIVE8"]["gray"]


def make_library(root, count):
    large = pydicom.dcmread(FIXTURES / "NATIVE16")
    large.Rows = large.Columns = 256
    rng = random.Random(543901)
    large.PixelData = struct.pack("<65536H", *(rng.randrange(4096) for _ in range(256 * 256)))
    marker = pydicom.dcmread(FIXTURES / "NATIVE8")
    marker.add_new((0x11, 0x10), "LO", "SYNTHETIC")
    marker.add_new((0x11, 0x1010), "OB", bytes(8192))  # Avoid inline data on Btrfs.
    root.mkdir()
    files = []
    for i in range(1, count + 1):
        ds = marker if i == count else large
        prefix = f"1.2.826.0.1.3680043.10.543.901.99.{i}"
        ds.StudyInstanceUID, ds.SeriesInstanceUID = prefix + ".1", prefix + ".2"
        ds.file_meta.MediaStorageSOPInstanceUID = ds.SOPInstanceUID = prefix + ".3"
        ds.PatientID = f"LAB{i:06}"
        path = root / f"S{i:06}" / "IM000001"
        path.parent.mkdir()
        pydicom.dcmwrite(path, ds, enforce_file_format=True)
        with path.open("rb") as stream:
            os.fsync(stream.fileno())
            header = pydicom.dcmread(stream, stop_before_pixels=True,
                                     specific_tags=["PatientID", "StudyInstanceUID", "SeriesInstanceUID", "SOPInstanceUID"])
        if (header.PatientID != f"LAB{i:06}" or header.StudyInstanceUID != prefix + ".1"
                or header.SeriesInstanceUID != prefix + ".2" or header.SOPInstanceUID != prefix + ".3"
                or header.file_meta.MediaStorageSOPInstanceUID != header.SOPInstanceUID):
            raise ValueError(f"Invalid synthetic identifiers in study {i}")
        files.append(path)
    return files


def resident_pages(files):
    if not files:
        return 0
    pages = subprocess.check_output(["fincore", "-rn", "-o", "PAGES", *files])
    return sum(map(int, pages.split()))


def prepare_cache(files, mode):
    for path in files:
        with path.open("rb") as stream:
            if mode == "warm":
                stream.read()
            else:
                os.posix_fadvise(stream.fileno(), 0, 0, os.POSIX_FADV_DONTNEED)
    # Check actual resident pages without faulting the DICOM files back in.
    resident = resident_pages(files)
    page = os.sysconf("SC_PAGE_SIZE")
    wanted = sum((p.stat().st_size + page - 1) // page for p in files) if mode == "warm" else 0
    if resident != wanted:
        raise RuntimeError(f"{mode}: expected {wanted} resident pages, observed {resident}")
    return resident


def wait_for(check, process, description):
    deadline = time.monotonic() + 30
    while time.monotonic() < deadline:
        if process.poll() is not None:
            raise RuntimeError(f"Viewer exited during {description}: {process.returncode}")
        result = check()
        if result:
            return result
        time.sleep(.025)
    raise TimeoutError(description)


def measure(executable, count, work, screen):
    env = dict(os.environ, FYNE_PLATFORM="x11", FYNE_SCALE="1", LIBGL_ALWAYS_SOFTWARE="1")
    for key in ("XDG_CONFIG_HOME", "XDG_CACHE_HOME", "XDG_DATA_HOME"):
        location = work / "environment" / key
        location.mkdir(parents=True, exist_ok=True)
        env[key] = str(location)
    start = time.monotonic_ns()

    def elapsed():
        return round((time.monotonic_ns() - start) / 1e6, 1)

    process = subprocess.Popen([executable], cwd="/", env=env, stdout=subprocess.DEVNULL)
    try:
        def visible():
            found = subprocess.run(["xdotool", "search", "--all", "--onlyvisible", "--maxdepth", "2",
                                    "--pid", str(process.pid), "--name", ".+"], stdout=subprocess.PIPE, timeout=5)
            if found.returncode not in (0, 1):
                found.check_returncode()
            return found.stdout.splitlines()

        wid = wait_for(visible, process, "visible window")[0].decode()
        mapped_ms = elapsed()
        win = screen.create_resource_object("window", int(wid))
        geom = win.get_geometry()
        standalone = welcome_size((geom.width, geom.height))
        if standalone and count:
            folder = work / "open-empty"
            folder.mkdir(exist_ok=True)
            open_folder(wid, str(folder))
            wait_for(lambda: win.get_geometry().width >= 960, process, "viewer created after folder selection")
            geom = win.get_geometry()
        if screen.screen().root_depth != 24 or (count and (geom.width < 960 or geom.height < 640)):
            raise RuntimeError(f"unsupported X11 desktop profile: {geom.width}x{geom.height}")

        def pixels(x, y, width=1, height=1):
            return win.get_image(x, y, width, height, X.ZPixmap, 0xffffff).data

        # Welcome's title is centered; the old left-only menu probe missed it.
        wait_for(lambda: len(set(pixels(3, 3, min(geom.width - 6, 760), 44)[::4])) > 8,
                 process, "painted welcome/menu")
        painted_ms, image_ms = elapsed(), ""
        if count:
            query = f"LAB{count:06}"
            search(wid, query)
            # 24-bit TrueColor Xvfb uses four bytes per pixel. All three RGB channels are equal.
            last_click = 0
            retry_at = time.monotonic() + 3

            def opened():
                nonlocal last_click, retry_at
                data = pixels(0, 0, geom.width, geom.height)
                if len(data) != geom.width*geom.height*4:
                    raise ValueError("Expected a 24-bit Xvfb image with four bytes per pixel")
                rgb = bytearray(geom.width*geom.height*3)
                rgb[0::3], rgb[1::3], rgb[2::3] = data[2::4], data[1::4], data[0::4]
                if contains_phantom(rgb,geom.width,geom.height,GRAY):
                    return True
                if retry_at is not None and time.monotonic() >= retry_at:
                    print(f"Startup benchmark retried search for synthetic cohort of {count} studies", file=sys.stderr)
                    search(wid, query)
                    retry_at = None
                if time.monotonic() - last_click >= .35:
                    subprocess.run(["xdotool", "mousemove", "--window", wid, "130", "210",
                                    "mousedown", "1", "mouseup", "1"], check=True, timeout=10)
                    last_click = time.monotonic()
                return False

            wait_for(opened, process, "selected final study in Mi biblioteca")
            image_ms = elapsed()
        proc = Path(f"/proc/{process.pid}")
        status = dict(line.split(":", 1) for line in (proc / "status").read_text().splitlines())
        io = dict(line.split(":", 1) for line in (proc / "io").read_text().splitlines())
        if count:
            shot = work / "selected.png"
            subprocess.run(["import", "-window", wid, shot], check=True, timeout=10)
            subprocess.run([sys.executable, ROOT / "scripts/qa/check-library-frame.py", shot],
                           stdout=subprocess.DEVNULL, check=True, timeout=10)
        return (mapped_ms, painted_ms, image_ms, int(status["VmRSS"].split()[0]),
                int(status["VmHWM"].split()[0]), int(io["read_bytes"]), geom.width, geom.height)
    finally:
        stop_viewer(process, locals().get('wid'))



def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("viewer", type=Path)
    parser.add_argument("scratch_parent", type=Path, help="existing directory on the target medium")
    parser.add_argument("--runs", type=int, default=3)
    parser.add_argument("--studies", nargs="+", type=int, default=[0,100,1000], help="synthetic study counts; defaults preserve the full matrix")
    parser.add_argument("--compare", type=Path, help="earlier viewer binary for a paired comparison")
    args = parser.parse_args()
    if args.runs < 1 or any(n < 0 for n in args.studies):
        parser.error("--runs must be positive and --studies nonnegative")
    screen = display.Display()
    csvout = csv.writer(sys.stdout, lineterminator="\n")
    csvout.writerow(("binary", "studies", "files_bytes", "run", "cache", "pages_before", "mapped_ms",
                     "painted_ms", "selected_ms", "rss_kib", "peak_kib", "io_read_bytes", "client_width", "client_height", "pages_after"))
    for count in args.studies:
        with tempfile.TemporaryDirectory(dir=args.scratch_parent.resolve()) as tmp:
            work = Path(tmp)
            exe = work / "DICOMViewer"
            shutil.copy2(args.viewer, exe)
            viewers = [("viewer", exe)]
            if args.compare:
                previous = work / "DICOMViewer-previous"
                shutil.copy2(args.compare, previous)
                viewers.append(("previous", previous))
            files = make_library(work / "studies", count)
            size = sum(p.stat().st_size for p in files)
            for run in range(1, args.runs + 1):
                order = ("cold", "warm") if run % 2 else ("warm", "cold")
                for cache in order if files else ("empty",):
                    for label, viewer in viewers if run % 2 else reversed(viewers):
                        pages = prepare_cache(files, cache)
                        result = measure(viewer, count, work, screen)
                        csvout.writerow((label, count, size, run, cache, pages, *result, resident_pages(files)))
                        sys.stdout.flush()
    screen.close()


if __name__ == "__main__":
    main()
