import hashlib
import importlib.util
import json
import tempfile
import unittest
import zipfile
from pathlib import Path


SPEC = importlib.util.spec_from_file_location(
    "release", Path(__file__).resolve().parents[1] / "build" / "release.py"
)
release = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(release)


class ReleaseTests(unittest.TestCase):
    def setUp(self):
        directory = tempfile.TemporaryDirectory()
        self.addCleanup(directory.cleanup)
        self.root = Path(directory.name)
        (self.root / "assets").mkdir()
        (self.root / "LICENSE").write_text("License")
        (self.root / "assets" / "THIRD_PARTY.txt").write_text("Notices")
        manifests = {}
        for target, artifact in release.TARGETS.items():
            folder = self.root / "inputs" / artifact / "packages"
            folder.mkdir(parents=True, exist_ok=True)
            suffix = ".zip" if target.startswith("macos-") else ".exe" if target.startswith("windows-") else ""
            binary = folder / f"dicom-viewer-{target}{suffix}"
            if suffix == ".zip":
                with zipfile.ZipFile(binary, "w") as bundle:
                    bundle.writestr("DICOM Viewer.app/Contents/MacOS/DICOMViewer", b"test")
            else:
                binary.write_bytes(b"test")
            (folder / "unrelated.dcm").write_bytes(b"Excluded")
            manifest = manifests.setdefault(folder, dict(version=1, source_sha256="test-source", builds={}, files={}))
            manifest["builds"][target] = {}
            manifest["files"][f"packages/{binary.name}"] = hashlib.sha256(binary.read_bytes()).hexdigest()
        for folder, manifest in manifests.items():
            (folder / "manifest.json").write_text(json.dumps(manifest))

    def test_only_expected_executables_and_notices(self):
        out = self.root / "out"
        release.prepare(self.root / "inputs", out, self.root)
        self.assertEqual(len(list(out.glob("*.zip"))), len(release.TARGETS))
        with zipfile.ZipFile(out / "dicom-viewer-windows-386.zip") as archive:
            self.assertEqual(archive.namelist(), ["DICOMViewer.exe", "LICENSE", "THIRD_PARTY.txt"])
        with zipfile.ZipFile(out / "dicom-viewer-macos-arm64.zip") as archive:
            self.assertIn("DICOM Viewer.app/Contents/MacOS/DICOMViewer", archive.namelist())
            self.assertIn("LICENSE", archive.namelist())
        with zipfile.ZipFile(out / "dicom-viewer-linux-amd64.zip") as archive:
            self.assertEqual(archive.getinfo("DICOMViewer").external_attr >> 16 & 0o777, 0o755)
        self.assertEqual(len((out / "SHA256SUMS.txt").read_text().splitlines()), len(release.TARGETS))

    def test_tampered_artifact_does_not_produce_release_checksums(self):
        out = self.root / "out"
        binary = self.root / "inputs/linux-windows/packages/dicom-viewer-linux-amd64"
        binary.write_bytes(b"bad")
        with self.assertRaisesRegex(ValueError, "checksum differs"):
            release.prepare(self.root / "inputs", out, self.root)
        self.assertFalse((out / "SHA256SUMS.txt").exists())
