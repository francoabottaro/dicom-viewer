# DICOM Portable Viewer & Study Library · V1

Visor de radiografías y biblioteca transportable de originales DICOM, escrito en Go y Fyne. Funciona localmente y abre los originales en sólo lectura. Esta versión carece de validación para diagnóstico clínico.

## Descargas

Descargue el ZIP de la última versión para su equipo y descomprímalo completo.

| Sistema | Descarga |
|---|---|
| Windows | [Windows de 64 bits (x64)](https://github.com/francoabottaro/dicom-viewer/releases/latest/download/dicom-viewer-windows-amd64.zip) · [Windows de 32 bits (x86)](https://github.com/francoabottaro/dicom-viewer/releases/latest/download/dicom-viewer-windows-386.zip) |
| Linux | [x64](https://github.com/francoabottaro/dicom-viewer/releases/latest/download/dicom-viewer-linux-amd64.zip) · [ARM64](https://github.com/francoabottaro/dicom-viewer/releases/latest/download/dicom-viewer-linux-arm64.zip) · [x86 (32 bits)](https://github.com/francoabottaro/dicom-viewer/releases/latest/download/dicom-viewer-linux-386.zip) |
| macOS | Publicación pendiente de validación gráfica nativa en Apple Silicon e Intel. |

[Todas las versiones y sumas SHA-256](https://github.com/francoabottaro/dicom-viewer/releases)

## Inicio rápido

1. Descomprima la descarga de la tabla. En Windows, abra `DICOMViewer.exe` desde la carpeta extraída. En Linux, conserve el permiso de ejecución del visor.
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
- [Tareas abiertas](boards.md) · [Tareas completadas de la V1](docs/fix.md) · [Historial de cambios](docs/CHANGELOG.md).

Los paquetes de Windows de 32 y 64 bits pasaron las pruebas nativas en GitHub Actions. Los requisitos de desarrollo y los de ejecución se detallan en las guías enlazadas.
