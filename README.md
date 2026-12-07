# DICOM Portable Viewer & Study Library · V1

Visor de imágenes médicas y biblioteca portable de estudios DICOM, escrito en Go y Fyne. Funciona sin conexión y abre los originales en sólo lectura.

[English](README.en.md) · [Guía de uso](docs/user/GUIDE.es.md)

![Radiografía de tórax abierta en el visor 2D, con el explorador de series y la tira de miniaturas](screenshots/dx-torax.png)

Radiografía de tórax de The Cancer Imaging Archive (TCIA), Saltz et al. (2021), [COVID-19-NY-SBU · DOI 10.7937/TCIA.BBAG-2923](https://doi.org/10.7937/TCIA.BBAG-2923) · [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/).

Los estudios de radiografía, TC y RM de estas capturas se descargaron del catálogo de Saga IT, que redistribuye muestras de NCI Imaging Data Commons con la licencia de cada colección. [Descargar las muestras DICOM en Saga IT](https://saga-it.com/dicom/samples).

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

## Funciones básicas

### Abrir un estudio

Desde la pantalla de bienvenida, elija **Abrir carpeta** para leer un estudio descomprimido o **Abrir ZIP** para abrirlo directamente desde el archivo comprimido. El selector muestra únicamente ZIP válidos, aunque su extensión esté en mayúsculas, y carpetas para navegar. Los estudios abiertos aparecen en **Recientes**, donde se pueden buscar y marcar como favoritos.

<details>
<summary>Ver Bienvenida y el selector de ZIP</summary>

![Bienvenida del visor con un estudio sintético en Recientes](screenshots/bienvenida.png)

![Navegador de ZIP con la carpeta Series y dos archivos ZIP válidos](screenshots/selector-zip.png)

</details>

### Explorar series y revisar cortes

El **Explorador DICOM** de la izquierda reúne las series y muestra sus miniaturas y cantidades de cortes. Seleccione una serie y recórrala con la rueda o con la tira de miniaturas de la derecha. Use el control inferior para acercar o alejar. El botón **Pacientes y estudios** permite cambiar la selección cuando hay varios estudios abiertos.

| TC de abdomen | RM cerebral |
| --- | --- |
| ![Corte axial de TC de abdomen con su tira de cortes](screenshots/ct-abdomen.png) | ![Serie axial T2 de RM cerebral y sus miniaturas](screenshots/rm-cerebro.png) |
| Heller et al. (2019), TCIA, [C4KC-KiTS · DOI 10.7937/TCIA.2019.IX49E8NX](https://doi.org/10.7937/TCIA.2019.IX49E8NX) · [CC BY 3.0](https://creativecommons.org/licenses/by/3.0/) | Bakas et al. (2021), TCIA, [UPENN-GBM · DOI 10.7937/TCIA.709X-DN49](https://doi.org/10.7937/TCIA.709X-DN49) · [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/) |

### Ajustar la imagen, medir y comparar

- **Ventana y nivel** ajusta brillo y contraste al arrastrar sobre la imagen. Los presets aplican ajustes predefinidos y **LUT** cambia la paleta de visualización. **REST** recupera la presentación inicial.
- **Mediciones** permite marcar distancias, ángulos y áreas rectangulares, además de añadir flechas y texto. Las marcas confirmadas se conservan por corte durante la sesión. **Suprimir** borra las marcas del corte activo.
- **Paneles** permite poner varias series lado a lado. Seleccione un panel y luego una serie del explorador para cargarla allí.

### Reconstruir planos con MPR

Con una serie compatible, **MPR 2D** muestra los planos axial, coronal y sagital con líneas de referencia sincronizadas. **MPR 3D** muestra esos tres planos en una vista isométrica experimental, con controles para mostrar u ocultar cada plano y mover su corte.

| MPR 2D con un fantoma sintético | MPR 3D con el mismo fantoma |
| --- | --- |
| ![Reconstrucción axial, coronal y sagital con líneas de referencia de colores](screenshots/mpr-zip.png) | ![Tres planos ortogonales en perspectiva con controles de posición](screenshots/mpr-3d.png) |

[Requisitos de la serie y controles de MPR](docs/user/MPR.md).

<details>
<summary>Ver el mismo fantoma en 2D en Linux y Windows</summary>

El ZIP sintético contiene dos series con 53 cortes en total.

![Serie axial del fantoma abierta en el explorador 2D de Linux](screenshots/explorador-zip.png)

![Fantoma sintético abierto en Windows x64 mediante Wine](screenshots/visor-windows.png)

</details>

### Guardar y transportar estudios

**Mi biblioteca** reúne los estudios almacenados localmente. Desde **Archivo** puede agregar originales a la biblioteca, exportar una selección o crear un **paquete portable** que incluye el visor para el sistema elegido y los estudios seleccionados. Las copias conservan los datos identificables del DICOM.

## Documentación

El visor está disponible para uso, modificación y redistribución gratuita con fines no comerciales. [Licencia del visor](LICENSE).

- [Índice completo](docs/README.md).
- [Compilar y generar paquetes de muestra](docs/development/BUILD.md).
- [Plataformas verificadas y limitaciones](docs/reference/COMPATIBILITY.md).
- [Portabilidad, biblioteca y medios de sólo lectura](docs/reference/PORTABILITY.md).
- [Pruebas y evidencias](docs/development/TESTING.md).
- [Tareas abiertas](boards.md) · [Tareas completadas de la V1](docs/fix.md) · [Historial de cambios](docs/CHANGELOG.md).
