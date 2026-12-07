# DICOM Portable Viewer & Study Library · V1

Visor de radiografías y biblioteca transportable de originales DICOM, escrito en Go y Fyne. Funciona localmente y abre los originales en sólo lectura.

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

![Bienvenida del visor con un estudio sintético en Recientes](screenshots/bienvenida.png)

![Navegador de ZIP con la carpeta Series y dos archivos ZIP válidos](screenshots/selector-zip.png)

### Explorar series y revisar cortes

El **Explorador DICOM** de la izquierda reúne las series y muestra sus miniaturas y cantidades de cortes. Seleccione una serie y recórrala con la rueda o con la tira de miniaturas de la derecha. Use el control inferior para acercar o alejar. El botón **Pacientes y estudios** permite cambiar la selección cuando hay varios estudios abiertos.

![Visor 2D con las dos series del ZIP de ejemplo a la izquierda y los cortes de la serie activa a la derecha](screenshots/explorador-zip.png)

### Ajustar la imagen, medir y comparar

- **Ventana y nivel** ajusta brillo y contraste al arrastrar sobre la imagen. Los presets aplican ajustes predefinidos y **LUT** cambia la paleta de visualización. **REST** recupera la presentación inicial.
- **Mediciones** permite marcar distancias, ángulos y áreas rectangulares, además de añadir flechas y texto. Las marcas confirmadas se conservan por corte durante la sesión. **Suprimir** borra las marcas del corte activo.
- **Paneles** permite poner varias series lado a lado. Seleccione un panel y luego una serie del explorador para cargarla allí.

### Reconstruir planos con MPR

Con una serie compatible, **MPR 2D** muestra los planos axial, coronal y sagital con líneas de referencia sincronizadas. **MPR 3D** ofrece una vista experimental de esos tres planos en perspectiva isométrica.

Las dos vistas MPR usan la misma serie axial del fantoma que se muestra en el explorador 2D.

![MPR 2D del fantoma con los planos axial, coronal y sagital sincronizados](screenshots/mpr-zip.png)

![MPR 3D del mismo fantoma, con tres planos isométricos y controles para moverlos](screenshots/mpr-3d.png)

### Guardar y transportar estudios

**Mi biblioteca** reúne los estudios almacenados localmente. Desde **Archivo** puede agregar originales a la biblioteca, exportar una selección o crear un **paquete portable** que incluye el visor para el sistema elegido y los estudios seleccionados. Las copias conservan los datos identificables del DICOM.

### Probar con un ZIP de ejemplo

Las capturas del fantoma muestran el visor en Linux abriendo `Fantoma-sintetico-demo.zip` directamente. El ZIP sintético tiene dos series con 53 cortes en total.

<details>
<summary>Captura adicional en Windows x64, ejecutado con Wine</summary>

![Visor DICOM de Windows en modo 2D con el mismo fantoma sintético](screenshots/visor-windows.png)

</details>

[Guía de uso](docs/user/GUIDE.es.md) · [English](README.en.md)

## Documentación

El visor está disponible para uso, modificación y redistribución gratuita con fines no comerciales. [Licencia del visor](LICENSE).

- [Índice completo](docs/README.md).
- [Compilar y generar paquetes de muestra](docs/development/BUILD.md).
- [Plataformas verificadas y limitaciones](docs/reference/COMPATIBILITY.md).
- [Portabilidad, biblioteca y medios de sólo lectura](docs/reference/PORTABILITY.md).
- [Pruebas y evidencias](docs/development/TESTING.md).
- [Tareas abiertas](boards.md) · [Tareas completadas de la V1](docs/fix.md) · [Historial de cambios](docs/CHANGELOG.md).

Los paquetes de Windows de 32 y 64 bits pasaron las pruebas nativas en GitHub Actions. Los requisitos de desarrollo y los de ejecución se detallan en las guías enlazadas.
