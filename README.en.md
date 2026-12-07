# DICOM Portable Viewer & Study Library

Portable offline DICOM viewer and study library written in Go and Fyne. Original medical files are opened read-only. This software is not validated for clinical diagnosis.

## Downloads

Download the latest ZIP for your computer and extract the full package.

| Operating system | Download |
|---|---|
+| Windows | [x64](https://github.com/francoabottaro/dicom-viewer/releases/latest/download/dicom-viewer-windows-amd64.zip) · [x86 (32-bit)](https://github.com/francoabottaro/dicom-viewer/releases/latest/download/dicom-viewer-windows-386.zip) |
| Linux | [x64](https://github.com/francoabottaro/dicom-viewer/releases/latest/download/dicom-viewer-linux-amd64.zip) · [ARM64](https://github.com/francoabottaro/dicom-viewer/releases/latest/download/dicom-viewer-linux-arm64.zip) · [x86 (32-bit)](https://github.com/francoabottaro/dicom-viewer/releases/latest/download/dicom-viewer-linux-386.zip) |
| macOS | [Apple Silicon](https://github.com/francoabottaro/dicom-viewer/releases/latest/download/dicom-viewer-macos-arm64.zip) · [Intel](https://github.com/francoabottaro/dicom-viewer/releases/latest/download/dicom-viewer-macos-amd64.zip) |

[All releases and SHA-256 checksums](https://github.com/francoabottaro/dicom-viewer/releases)

## Quick start

1. Extract the download from the table. Preserve the viewer’s executable permissions on Linux.
2. Launch the viewer and choose **Open folder** or **Open ZIP**. To open the study included in a sample package, select **My library** and its series card.
3. Use **File → Add to library** or **Export study** to transport your studies. Copies retain identifiable DICOM data.

Window/level, presets, pseudocolor,2D measurements, comparison and orthogonal MPR are available within the supported format limits. [User guide](docs/user/GUIDE.en.md) · [Español](README.md).

## Documentation

The viewer is available for noncommercial use, modification, and free redistribution. [Viewer license](LICENSE).

- [Documentation index](docs/README.md).
- [Build and generate sample packages](docs/development/BUILD.md).
- [Verified platforms and limitations](docs/reference/COMPATIBILITY.md).
- [Portability, library and read-only media](docs/reference/PORTABILITY.md).
- [Tests and evidence](docs/development/TESTING.md).
- [Task board](boards.md) · [Change history](docs/CHANGELOG.md).

Windows was exercised under Wine; native Windows/macOS validation remains pending. The linked guides distinguish development dependencies from runtime requirements. Technical reference documents are in Spanish.
