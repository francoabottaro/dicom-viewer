# DICOM Portable Viewer & Study Library · V1

Offline medical image viewer and portable DICOM study library written in Go and Fyne. Original medical files are opened read-only.

[Español](README.md) · [User guide](docs/user/GUIDE.en.md)

![Chest radiograph open in the 2D viewer, with the series explorer and thumbnail strip](screenshots/dx-torax.png)

Chest radiograph from The Cancer Imaging Archive (TCIA), Saltz et al. (2021), [COVID-19-NY-SBU · DOI 10.7937/TCIA.BBAG-2923](https://doi.org/10.7937/TCIA.BBAG-2923) · [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/).

The radiograph, CT, and MRI studies shown here were downloaded from the Saga IT catalog, which redistributes samples from NCI Imaging Data Commons under each collection's license. [Download DICOM samples from Saga IT](https://saga-it.com/dicom/samples).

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

## Basic features

### Open a study

On the welcome screen, choose **Open folder** for an extracted study or **Open ZIP** to open it directly from the archive. The ZIP picker shows valid ZIP files, including uppercase extensions, and folders for navigation. Opened studies appear under **Recent**, where you can search for them and mark favorites.

<details>
<summary>See the welcome screen and ZIP picker</summary>

![Welcome screen with a synthetic study in the recent list](screenshots/bienvenida.png)

![ZIP picker showing the Series folder and two valid ZIP files](screenshots/selector-zip.png)

</details>

### Browse series and review slices

The **DICOM Explorer** on the left shows each series with a thumbnail and slice count. Select a series and browse it with the mouse wheel or the thumbnail strip on the right. Use the controls below the image to zoom. Use **Patients and studies** to switch between open studies.

| Abdominal CT | Brain MRI |
| --- | --- |
| ![Axial abdominal CT slice and its thumbnail strip](screenshots/ct-abdomen.png) | ![Axial T2 brain MRI series and its thumbnails](screenshots/rm-cerebro.png) |
| Heller et al. (2019), TCIA, [C4KC-KiTS · DOI 10.7937/TCIA.2019.IX49E8NX](https://doi.org/10.7937/TCIA.2019.IX49E8NX) · [CC BY 3.0](https://creativecommons.org/licenses/by/3.0/) | Bakas et al. (2021), TCIA, [UPENN-GBM · DOI 10.7937/TCIA.709X-DN49](https://doi.org/10.7937/TCIA.709X-DN49) · [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/) |

### Adjust, measure and compare images

- Use **Window/level** and drag on the image to adjust brightness and contrast. Use a preset for a predefined setting or **LUT** to change the display palette. **REST** restores the initial presentation.
- Use **Measurements** for distances, angles, and rectangular areas, or to add arrows and text. Confirmed marks are kept per slice during the session. Press **Delete** to clear marks on the active slice.
- Use **Layout** to compare series side by side. Select a pane, then choose the series to display there.

### Reconstruct planes with MPR

With a compatible series, **MPR 2D** displays the axial, coronal, and sagittal planes with linked crosshairs. **MPR 3D** displays those planes in an experimental isometric view, with controls to show or hide each plane and move its slice.

| MPR 2D with a synthetic phantom | MPR 3D with the same phantom |
| --- | --- |
| ![Axial, coronal, and sagittal reconstructions with colored reference lines](screenshots/mpr-zip.png) | ![Three orthogonal planes in perspective with position controls](screenshots/mpr-3d.png) |

[MPR series requirements and controls](docs/user/MPR.md).

<details>
<summary>See the same phantom in 2D on Linux and Windows</summary>

The synthetic ZIP contains two series with 53 slices in total.

![Axial phantom series open in the Linux 2D viewer](screenshots/explorador-zip.png)

![Synthetic phantom open in the Windows x64 viewer under Wine](screenshots/visor-windows.png)

</details>

### Store and carry studies

**My library** lists studies stored locally. In the **File** menu, you can add originals to the library, export selected studies, or create a **portable package** with the viewer for the chosen platform and the selected studies. DICOM copies retain identifiable data.

## Documentation

The viewer is available for noncommercial use, modification, and free redistribution. [Viewer license](LICENSE).

- [Documentation index](docs/README.md).
- [Build and generate sample packages](docs/development/BUILD.md).
- [Verified platforms and limitations](docs/reference/COMPATIBILITY.md).
- [Portability, library and read-only media](docs/reference/PORTABILITY.md).
- [Tests and evidence](docs/development/TESTING.md).
- [Open tasks](boards.md) · [Completed V1 tasks](docs/fix.md) · [Change history](docs/CHANGELOG.md).

Technical reference documents are in Spanish.
