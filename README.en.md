# DICOM Portable Viewer & Study Library · V1

Portable offline DICOM viewer and study library written in Go and Fyne. Original medical files are opened read-only.

## Windows

Downloads: [64-bit Windows (x64)](https://github.com/francoabottaro/dicom-viewer/releases/latest/download/dicom-viewer-windows-amd64.zip) · [32-bit Windows (x86)](https://github.com/francoabottaro/dicom-viewer/releases/latest/download/dicom-viewer-windows-386.zip).

1. Right-click the ZIP and choose **Extract All**.
2. Run `DICOMViewer.exe` from the extracted folder. The program is included in the ZIP and runs without an installer.

## Linux

Downloads: [64-bit Linux (x64)](https://github.com/francoabottaro/dicom-viewer/releases/latest/download/dicom-viewer-linux-amd64.zip) · [Linux ARM64](https://github.com/francoabottaro/dicom-viewer/releases/latest/download/dicom-viewer-linux-arm64.zip) · [32-bit Linux (x86)](https://github.com/francoabottaro/dicom-viewer/releases/latest/download/dicom-viewer-linux-386.zip).

Extract the full ZIP and run `DICOMViewer`. From a terminal in the extracted folder:

```sh
chmod +x DICOMViewer
./DICOMViewer
```

The viewer uses the system graphics libraries. [Linux runtime requirements](docs/reference/COMPATIBILITY.md).

The macOS release is pending native graphics validation. [All releases and SHA-256 checksums](https://github.com/francoabottaro/dicom-viewer/releases).

## Open studies and try the viewer

- Launch the viewer and choose **Open folder** or **Open ZIP** to view your own studies.
- The local examples `DICOM/Visor-Windows-x64-Fantoma-V1.zip` and `DICOM/Visor-Linux-x64-Fantoma-V1.zip` include the executable and a 53-slice synthetic study. Extract the full ZIP and run the viewer from the extracted folder. On the welcome screen, choose **Open folder** and select `studies/DICOM` inside the package. The phantom also appears in the viewer's **My library**.
- Use **File → Create portable package…** to carry the viewer alongside your own studies. Copies retain identifiable DICOM data.

Window/level, presets, pseudocolor, 2D measurements, comparison and orthogonal MPR are available within the supported format limits. [User guide](docs/user/GUIDE.en.md) · [Español](README.md).

## Screenshots

These screenshots show the viewers in Linux and Windows using the same synthetic phantom from `Fantoma-sintetico-demo.zip`.

**Linux x64**

![DICOM viewer welcome screen](screenshots/bienvenida.png)

![DICOM viewer in 2D mode with a synthetic phantom](screenshots/visor-2d.png)

The same axial phantom series appears below in orthogonal MPR. MPR 2D links the axial, coronal and sagittal views. Experimental MPR 3D shows those planes in an isometric view.

![MPR 2D with linked axial, coronal and sagittal views of the phantom](screenshots/mpr-zip.png)

![Isometric MPR 3D planes and slice controls for the same synthetic phantom](screenshots/mpr-3d.png)

**Windows x64 (running under Wine)**

![Windows DICOM viewer in 2D mode with the same synthetic phantom](screenshots/visor-windows.png)

## Documentation

The viewer is available for noncommercial use, modification, and free redistribution. [Viewer license](LICENSE).

- [Documentation index](docs/README.md).
- [Build and generate sample packages](docs/development/BUILD.md).
- [Verified platforms and limitations](docs/reference/COMPATIBILITY.md).
- [Portability, library and read-only media](docs/reference/PORTABILITY.md).
- [Tests and evidence](docs/development/TESTING.md).
- [Open tasks](boards.md) · [Completed V1 tasks](docs/fix.md) · [Change history](docs/CHANGELOG.md).

The 32-bit and 64-bit Windows packages passed native tests in GitHub Actions. The linked guides distinguish development dependencies from runtime requirements. Technical reference documents are in Spanish.
