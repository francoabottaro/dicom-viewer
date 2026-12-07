# DICOM Portable Viewer & Study Library · V1

Visor de radiografías y biblioteca transportable de originales DICOM, escrito en Go y Fyne. Funciona localmente y abre los originales en sólo lectura. Esta versión carece de validación para diagnóstico clínico.

## Windows

Descargas: [Windows de 64 bits (x64)](https://github.com/francoabottaro/dicom-viewer/releases/latest/download/dicom-viewer-windows-amd64.zip) · [Windows de 32 bits (x86)](https://github.com/francoabottaro/dicom-viewer/releases/latest/download/dicom-viewer-windows-386.zip).

1. Pulse con el botón derecho sobre el ZIP y elija **Extraer todo**.
2. Abra `DICOMViewer.exe` desde la carpeta extraída. El programa viene dentro del ZIP y se ejecuta sin instalador.

## Linux

Descargas: [Linux de 64 bits (x64)](https://github.com/francoabottaro/dicom-viewer/releases/latest/download/dicom-viewer-linux-amd64.zip) · [Linux ARM64](https://github.com/francoabottaro/dicom-viewer/releases/latest/download/dicom-viewer-linux-arm64.zip) · [Linux de 32 bits (x86)](https://github.com/francoabottaro/dicom-viewer/releases/latest/download/dicom-viewer-linux-386.zip).

Descomprima el ZIP completo y abra `DICOMViewer`. Desde una terminal en la carpeta extraída:

```sh
chmod +x DICOMViewer
./DICOMViewer
```

El visor usa las bibliotecas gráficas del sistema. [Requisitos de ejecución en Linux](docs/reference/COMPATIBILITY.md).

La publicación para macOS sigue pendiente de validación gráfica. [Todas las versiones y sumas SHA-256](https://github.com/francoabottaro/dicom-viewer/releases).

## Abrir estudios y probar el visor

- Para sus propios estudios, ejecute el visor y elija **Abrir carpeta** o **Abrir ZIP**.
- Los ejemplos locales `DICOM/Visor-Windows-x64-Fantoma-V1.zip` y `DICOM/Visor-Linux-x64-Fantoma-V1.zip` traen el ejecutable y un estudio sintético de 53 cortes. Extraiga el ZIP completo y ejecute el visor dentro de la carpeta extraída. Desde Bienvenida, use **Abrir carpeta** y seleccione `studies/DICOM` dentro del paquete. El fantoma también aparece en **Mi biblioteca** del visor.
- Para llevarse el visor junto con sus propios estudios, use **Archivo → Crear paquete portable…**. Las copias conservan los datos identificables del DICOM.

La aplicación ofrece ventana/nivel, presets, pseudocolor, mediciones 2D, comparación y MPR ortogonal dentro de los formatos admitidos. [Guía de uso](docs/user/GUIDE.es.md) · [English](README.en.md).

## Capturas del visor

Las capturas muestran los visores incluidos en los ZIP de `DICOM/` con el fantoma sintético del propio paquete.

**Linux x64**

![Pantalla de Bienvenida del visor DICOM](screenshots/bienvenida.png)

![Visor DICOM en modo 2D con un fantoma sintético](screenshots/visor-2d.png)

**Windows x64 (ejecutado con Wine)**

![Visor DICOM de Windows en modo 2D con el mismo fantoma sintético](screenshots/visor-windows.png)

## Documentación

El visor está disponible para uso, modificación y redistribución gratuita con fines no comerciales. [Licencia del visor](LICENSE).

- [Índice completo](docs/README.md).
- [Compilar y generar paquetes de muestra](docs/development/BUILD.md).
- [Plataformas verificadas y limitaciones](docs/reference/COMPATIBILITY.md).
- [Portabilidad, biblioteca y medios de sólo lectura](docs/reference/PORTABILITY.md).
- [Pruebas y evidencias](docs/development/TESTING.md).
- [Tareas abiertas](boards.md) · [Tareas completadas de la V1](docs/fix.md) · [Historial de cambios](docs/CHANGELOG.md).

Los paquetes de Windows de 32 y 64 bits pasaron las pruebas nativas en GitHub Actions. Los requisitos de desarrollo y los de ejecución se detallan en las guías enlazadas.
