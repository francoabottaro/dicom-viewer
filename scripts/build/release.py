"""Prepare the public downloads from this run's verified artifacts."""

import argparse
import hashlib
import json
import shutil
import zipfile
from pathlib import Path


TARGETS = {
    "linux-amd64": "linux-windows",
    "windows-386": "linux-windows",
    "windows-amd64": "linux-windows",
    "macos-amd64": "macos-amd64",
    "macos-arm64": "macos-arm64",
    "linux-386": "experimental-linux-386",
    "linux-arm64": "experimental-linux-arm64",
}


def sha256(path):
    with path.open("rb") as stream:
        return hashlib.file_digest(stream, "sha256").hexdigest()


def prepare(artifacts, destination, checkout):
    destination.mkdir()
    notices = [checkout / "LICENSE", checkout / "assets/THIRD_PARTY.txt"]
    downloads = []
    source_digest = None
    for target, artifact in TARGETS.items():
        packages = artifacts / artifact / "packages"
        manifest = json.loads((packages / "manifest.json").read_text(encoding="utf-8"))
        if manifest["version"] != 1 or target not in manifest["builds"]:
            raise ValueError(f"Missing verified build for {target}")
        if source_digest is None:
            source_digest = manifest["source_sha256"]
        if source_digest != manifest["source_sha256"]:
            raise ValueError(f"Source snapshot differs for {target}")
        name = f"dicom-viewer-{target}"
        mac = target.startswith("macos-")
        suffix = ".zip" if mac else ".exe" if target.startswith("windows-") else ""
        binary = packages / (name + suffix)
        if sha256(binary) != manifest["files"][f"packages/{binary.name}"]:
            raise ValueError(f"Artifact checksum differs for {target}")
        output = destination / (name + ".zip")
        if mac:
            shutil.copyfile(binary, output)
        with zipfile.ZipFile(output, "a" if mac else "w", zipfile.ZIP_DEFLATED) as archive:
            if not mac:
                executable = zipfile.ZipInfo.from_file(binary, "DICOMViewer" + suffix)
                executable.external_attr = 0o100755 << 16
                executable.compress_type = zipfile.ZIP_DEFLATED
                with binary.open("rb") as data, archive.open(executable, "w") as member:
                    shutil.copyfileobj(data, member)
            for notice in notices:
                archive.write(notice, notice.name)
        downloads.append(output)
    checksum_file = destination / "SHA256SUMS.txt"
    checksum_file.write_text(
        "".join(f"{sha256(path)}  {path.name}\n" for path in sorted(downloads)),
        encoding="utf-8",
    )


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("artifacts", type=Path)
    parser.add_argument("destination", type=Path)
    args = parser.parse_args()
    prepare(args.artifacts, args.destination, Path(__file__).resolve().parents[2])
