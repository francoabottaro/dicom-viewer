# DICOM Portable Viewer & Study Library

Visor de radiografías y biblioteca transportable de originales DICOM, escrito en Go y Fyne. Funciona localmente y abre los originales en sólo lectura. Esta versión carece de validación para diagnóstico clínico.

## Descargas

Descargue el ZIP de la última versión para su equipo y descomprímalo completo.

| Sistema | Descarga |
|---|---|
+| Windows | [x64](https://github.com/francoabottaro/dicom-viewer/releases/latest/download/dicom-viewer-windows-amd64.zip) · [x86 (32-bit)](https://github.com/francoabottaro/dicom-viewer/releases/latest/download/dicom-viewer-windows-386.zip) |
| Linux | [x64](https://github.com/francoabottaro/dicom-viewer/releases/latest/download/dicom-viewer-linux-amd64.zip) · [ARM64](https://github.com/francoabottaro/dicom-viewer/releases/latest/download/dicom-viewer-linux-arm64.zip) · [x86 (32-bit)](https://github.com/francoabottaro/dicom-viewer/releases/latest/download/dicom-viewer-linux-386.zip) |
| macOS | [Apple Silicon](https://github.com/francoabottaro/dicom-viewer/releases/latest/download/dicom-viewer-macos-arm64.zip) · [Intel](https://github.com/francoabottaro/dicom-viewer/releases/latest/download/dicom-viewer-macos-amd64.zip) |

[Todas las versiones y sumas SHA-256](https://github.com/francoabottaro/dicom-viewer/releases)

## Inicio rápido

1. Descomprima la descarga de la tabla. En Linux conserve el permiso de ejecución del visor.
2. Ejecute el visor y elija **Abrir carpeta** o **Abrir ZIP**. Para el estudio incluido en un paquete de muestra, seleccione **Mi biblioteca** y su tarjeta de serie.
3. Para transportar sus propios estudios, use **Archivo → Agregar a biblioteca** o **Exportar estudio**. Las copias conservan los datos identificables del DICOM.

La aplicación ofrece ventana/nivel, presets, pseudocolor, mediciones2D, comparación y MPR ortogonal dentro de los formatos admitidos. [Guía de uso](docs/user/GUIDE.es.md) · [English](README.en.md).

## Documentación

El visor está disponible para uso, modificación y redistribución gratuita con fines no comerciales. [Licencia del visor](LICENSE).

- [Índice completo](docs/README.md).
- [Compilar y generar paquetes de muestra](docs/development/BUILD.md).
- [Plataformas verificadas y limitaciones](docs/reference/COMPATIBILITY.md).
- [Portabilidad, biblioteca y medios de sólo lectura](docs/reference/PORTABILITY.md).
- [Pruebas y evidencias](docs/development/TESTING.md).
- [Estado de las tareas](boards.md) · [Historial de cambios](docs/CHANGELOG.md).

Windows se ensayó bajo Wine; la validación nativa Windows/macOS continúa pendiente. Los requisitos de desarrollo y los de ejecución se detallan en las guías enlazadas.
