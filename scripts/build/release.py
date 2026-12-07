"""Prepare public downloads from a verified local package manifest."""

import argparse
import hashlib
import json
import shutil
import zipfile
from pathlib import Path

from artifacts import source_digest

TARGETS = ("linux-amd64", "windows-386", "windows-amd64", "linux-386", "linux-arm64")


def sha256(path):
    with path.open("rb") as stream:
        return hashlib.file_digest(stream, "sha256").hexdigest()


def prepare(dist, destination, checkout):
    packages = dist / "packages"
    manifest = json.loads((packages / "manifest.json").read_text(encoding="utf-8"))
    if manifest["version"] != 1 or manifest["source_sha256"] != source_digest(checkout):
        raise ValueError("Package manifest does not match the local sources")
    destination.mkdir()
    notices = [checkout / "LICENSE", checkout / "assets/THIRD_PARTY.txt"]
    downloads = []
    for target in TARGETS:
        if target not in manifest["builds"]:
            raise ValueError(f"Missing verified build for {target}")
        name = f"dicom-viewer-{target}"
        suffix = ".exe" if target.startswith("windows-") else ""
        binary = packages / (name + suffix)
        if sha256(binary) != manifest["files"][f"packages/{binary.name}"]:
            raise ValueError(f"Artifact checksum differs for {target}")
        output = destination / (name + ".zip")
        with zipfile.ZipFile(output, "w", zipfile.ZIP_DEFLATED) as archive:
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
    parser.add_argument("dist", type=Path)
    parser.add_argument("destination", type=Path)
    args = parser.parse_args()
    prepare(args.dist, args.destination, Path(__file__).resolve().parents[2])
