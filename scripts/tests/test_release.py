import hashlib
import json
import sys
import tempfile
import unittest
import zipfile
from pathlib import Path


sys.path.insert(0, str(Path(__file__).resolve().parents[1] / "build"))
import release


class ReleaseTests(unittest.TestCase):
    def setUp(self):
        directory = tempfile.TemporaryDirectory()
        self.addCleanup(directory.cleanup)
        self.root = Path(directory.name)
        (self.root / "assets").mkdir()
        (self.root / "LICENSE").write_text("License")
        (self.root / "assets" / "THIRD_PARTY.txt").write_text("Notices")
        for filename in ("go.mod", "go.sum", "license.go"):
            (self.root / filename).write_text(filename)
        folder = self.root / "inputs" / "packages"
        folder.mkdir(parents=True)
        (folder / "unrelated.dcm").write_bytes(b"Excluded")
        manifest = dict(version=1, source_sha256=release.source_digest(self.root), builds={}, files={})
        for target in release.TARGETS:
            suffix = ".exe" if target.startswith("windows-") else ""
            binary = folder / f"dicom-viewer-{target}{suffix}"
            binary.write_bytes(b"test")
            manifest["builds"][target] = {}
            manifest["files"][f"packages/{binary.name}"] = hashlib.sha256(binary.read_bytes()).hexdigest()
        (folder / "manifest.json").write_text(json.dumps(manifest))

    def test_only_expected_executables_and_notices(self):
        out = self.root / "out"
        release.prepare(self.root / "inputs", out, self.root)
        self.assertEqual(len(list(out.glob("*.zip"))), len(release.TARGETS))
        with zipfile.ZipFile(out / "dicom-viewer-windows-386.zip") as archive:
            self.assertEqual(archive.namelist(), ["DICOMViewer.exe", "LICENSE", "THIRD_PARTY.txt"])
        with zipfile.ZipFile(out / "dicom-viewer-linux-amd64.zip") as archive:
            self.assertEqual(archive.getinfo("DICOMViewer").external_attr >> 16 & 0o777, 0o755)
        self.assertEqual(len((out / "SHA256SUMS.txt").read_text().splitlines()), len(release.TARGETS))

    def test_tampered_artifact_does_not_produce_release_checksums(self):
        out = self.root / "out"
        binary = self.root / "inputs/packages/dicom-viewer-linux-amd64"
        binary.write_bytes(b"bad")
        with self.assertRaisesRegex(ValueError, "checksum differs"):
            release.prepare(self.root / "inputs", out, self.root)
        self.assertFalse((out / "SHA256SUMS.txt").exists())

    def test_source_changes_prevent_packaging(self):
        (self.root / "go.mod").write_text("changed")
        out = self.root / "out"
        with self.assertRaisesRegex(ValueError, "does not match the local sources"):
            release.prepare(self.root / "inputs", out, self.root)
        self.assertFalse(out.exists())
