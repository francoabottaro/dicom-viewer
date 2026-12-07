# Contexto del proyecto Estudios · visor DICOM e inventario

## Qué hace el programa

**DICOM Portable Viewer & Study Library** es una aplicación de escritorio escrita en Go con Fyne. Sirve para consultar, comparar y transportar estudios DICOM sin conexión. Abre los originales en sólo lectura. La versión actual carece de validación para diagnóstico clínico. [Guía de uso](../user/GUIDE.es.md).

- **Abrir y encontrar estudios.** Desde Bienvenida se pueden abrir carpetas y ZIP, buscar accesos recientes y guardar favoritos. El visor también admite archivos individuales, DICOMDIR y rutas por argumentos o arrastre. El catálogo agrupa los objetos por paciente, estudio y serie mientras avanza el escaneo.
- **Ver y comparar imágenes.** El explorador lateral muestra series y el panel derecho permite recorrer sus cortes. Se pueden comparar hasta cuatro paneles, desplazar y ampliar la imagen, ajustar ventana y nivel, usar presets y tablas de color, invertir, rotar y voltear. Las herramientas 2D incluyen distancia, ángulo, flecha y texto. Las marcas quedan asociadas al corte durante la sesión.
- **Reconstruir planos.** MPR 2D presenta los planos axial, coronal y sagital sincronizados cuando la serie tiene geometría ortogonal regular. MPR 3D abre otra pestaña con una proyección isométrica experimental de esos tres planos y cámara fija. [Guía de MPR](../user/MPR.md).
- **Guardar y transportar.** Mi biblioteca descubre los estudios de la carpeta configurada, que por defecto es `studies/` junto al visor. Se pueden agregar copias, exportar selecciones y crear paquetes con un ejecutable. Las copias conservan los datos identificables que contienen los DICOM. [Portabilidad y almacenamiento](../reference/PORTABILITY.md).

La visualización cubre principalmente DICOM Part 10 monocromo nativo de un fotograma y 8 o 16 bits. Algunos objetos de otras transferencias se pueden catalogar y copiar. Los formatos admitidos y las plataformas comprobadas se detallan por separado. [Soporte DICOM](../reference/DICOM_SUPPORT.md) · [Compatibilidad](../reference/COMPATIBILITY.md).

## Flujo de uso

1. **Iniciar.** Al ejecutar el programa sin argumentos aparece Bienvenida. Desde allí se pueden abrir carpetas, ZIP y accesos recientes. **Archivo → Inicio** vuelve a la misma vista desde el escritorio. La cabecera permite cambiar el idioma ES/EN y el tema. La lista de recientes admite búsqueda, orden, favoritos, edición de alias y agrupación por paciente. Una agrupación demográfica sin identidad confirmada se marca como **Posible coincidencia**.
2. **Elegir la fuente.** **Mi biblioteca** muestra los estudios de la raíz portable o de la biblioteca configurada. **Estudios abiertos** reúne fuentes externas. La apertura externa permite explorar los archivos en su ubicación. Para guardar una copia en la biblioteca se usa **Agregar a biblioteca**, con una selección y confirmación propias.
3. **Explorar.** El visor presenta un explorador de series a la izquierda, pestañas de pacientes, paneles de imagen con datos clínicos y técnicos, y una tira de cortes a la derecha. El usuario puede elegir un panel de destino, abrir una serie allí y recorrerla con la rueda. Los layouts permiten uno, dos o cuatro paneles. El zoom y el encuadre se conservan al recorrer cortes de la misma serie.
4. **Ajustar y medir.** Cada panel tiene su presentación, zoom y posición. La sincronización opcional se limita a vistas compatibles. Ajustar ventana y nivel, elegir una LUT o invertir una vista cambia su presentación. Las distancias, ángulos, flechas y textos se anclan a la imagen original. Cuando el archivo aporta espaciado, la unidad refleja la calibración disponible.
5. **Reconstruir y transportar.** Una serie compatible se puede abrir en pestañas MPR 2D y MPR 3D separadas. **Exportar estudio** permite seleccionar una imagen, una serie, un estudio o varios estudios. **Crear paquete portable** agrega un ejecutable del destino elegido. Retirar un acceso de recientes y borrar una copia importada son acciones con confirmaciones distintas.

## Cómo se organiza el código

| Ruta | Función |
|---|---|
| `cmd/viewer/` | Punto de entrada del ejecutable y arranque de la aplicación. |
| `internal/ui/` | Bienvenida, Inicio, visor multipanel y componentes gráficos. |
| `internal/app/` | Sesión de estudios, colas de trabajo y coordinación de biblioteca. |
| `internal/infra/source/`, `internal/infra/filesystem/`, `internal/infra/archive/` y `internal/domain/dicom/` | Acceso a archivos y ZIP, escaneo, catálogo y lectura de DICOM. |
| `internal/domain/imaging/`, `internal/domain/presets/`, `internal/domain/viewport/`, `internal/domain/measurement/` e `internal/domain/mpr/` | Transformaciones de presentación, render, mediciones y reconstrucción ortogonal. |
| `internal/infra/config/`, `internal/infra/platform/`, `internal/infra/cache/`, `internal/app/session/` e `internal/infra/transfer/` | Configuración portable, soporte del sistema operativo, cachés, estado de sesión e importación y exportación. |
| `internal/shared/i18n/` e `internal/shared/help/` | Traducciones español/inglés y ayudas de interfaz. |
| `assets/` y `testdata/` | Recursos del programa y muestras para pruebas. |
| `scripts/` y `.github/` | Compilación, empaquetado, verificación, benchmarks, generación de muestras y CI. |
| `docs/` | Guías de uso, arquitectura, especificación, referencia y registros de pruebas. |
| `dist/` | Binarios, paquetes, ejemplos y otros artefactos de la distribución local. |

La ventana usa trabajadores cancelables para escanear y renderizar. Los módulos de lectura y procesamiento separan las muestras DICOM originales de su presentación en pantalla, y la sesión comparte imágenes entre vistas con cachés acotadas. Para seguir el código desde el arranque, consulte [el punto de entrada](../../cmd/viewer/main.go) y [el mapa de arquitectura](ARCHITECTURE.md).

### Del archivo a la imagen

1. `cmd/viewer/main.go` resuelve la ubicación del ejecutable y abre la configuración. `internal/ui/ui.go` crea la aplicación Fyne y elige la superficie de arranque. `internal/ui/home/shell/` coordina el arranque, la ventana y el ciclo de vida.
2. `internal/infra/filesystem/` enumera los orígenes autorizados, identifica los objetos DICOM, sigue referencias DICOMDIR y publica un catálogo progresivo. `internal/infra/source/` representa cada original con acceso de lectura secuencial o aleatoria. `internal/infra/archive/` valida los ZIP y permite leer miembros Store o materializar individualmente miembros Deflate para visualizarlos.
3. `internal/domain/dicom/` adapta godicom para leer metadatos y decodificar muestras nativas cuando una vista las solicita. `internal/app/session/` mantiene el catálogo de la sesión y comparte referencias a imágenes. `internal/infra/cache/` limita la retención de imágenes y metadatos por presupuesto de bytes.
4. `internal/domain/imaging/` aplica modalidad, ventana o VOI LUT, presentación y ajustes manuales en su orden. `internal/domain/presets/` reúne los presets y tablas RGB. `internal/domain/viewport/` aplica la geometría de pantalla. El HUD y las anotaciones se dibujan sobre la imagen resultante. Al navegar, la vista conserva la última imagen completa hasta que llega la siguiente.
5. `internal/domain/mpr/` valida que la serie forme un volumen ortogonal regular y extrae los planos con su espaciado físico. MPR 2D y 3D pueden compartir el volumen de una misma serie y versión, y cada pestaña conserva su propia presentación. `internal/infra/transfer/` trabaja por separado con los bytes originales para verificar las copias y publicar las transferencias completas.

### Dónde modificar la interfaz

| Carpeta | Responsabilidad |
|---|---|
| `internal/ui/home/shell/` | Composición de la ventana, menús, atajos, layouts, pestañas y coordinación entre visores. |
| `internal/ui/welcome/` | Lanzador y vista compartida de recientes. Los subpaquetes `recents` y `patient` administran accesos y agrupación de pacientes. |
| `internal/ui/home/shell/start_panel.go` | Montaje y foco de la misma Bienvenida dentro de Archivo → Inicio. |
| `internal/ui/home/viewer2d/` | Paneles 2D, tira de cortes, presentación y anotaciones. |
| `internal/ui/home/library/` | Menús y diálogos de biblioteca, importación, exportación y comparación por carpetas. |
| `internal/ui/home/browser/` | Tarjetas, búsqueda y navegación del explorador lateral de series. |
| `internal/ui/shared/picker/` | Selector de ubicaciones, carpetas y archivos. |
| `internal/ui/home/viewer2d/hud/` | HUD y presentación de metadatos que comparten las vistas. |
| `internal/ui/home/mpr/` | Pestañas, controles y referencias gráficas de los planos ortogonales. |
| `internal/ui/shared/components/` y `internal/ui/shared/theme/` | Controles, iconos, colores y estilos reutilizables. |

### Qué guarda el visor

| Ubicación | Contenido y ciclo de vida |
|---|---|
| `config/` junto al ejecutable | Archivos JSON de preferencias portables, presentación, recientes y alias. Se escriben bajo demanda. El idioma se guarda en las preferencias de Fyne. |
| `studies/` o biblioteca elegida | Originales descubiertos en esa raíz y copias importadas. La configuración puede guardar una referencia relativa para trasladar el visor junto con la biblioteca. |
| `exports/` o destino elegido | Copias exportadas, ZIP y paquetes portables. Los DICOM mantienen los datos identificables del original. |
| `cache/` o un temporal privado del sistema | Materialización selectiva de miembros ZIP y archivos propios de la sesión. Si la biblioteca carece de permiso de escritura, el visor puede usar una raíz temporal separada y lo indica. |
| `os.UserCacheDir()/dicom-viewer/mpr-v1` | Volúmenes y derivados DICOM de MPR reutilizables. Esta caché está fuera de la carpeta portable y puede contener datos identificables. |
| Memoria de la sesión | Catálogo, imágenes compartidas, estado de vistas y anotaciones 2D. Cerrar una pestaña cancela su trabajo. Las marcas confirmadas quedan disponibles al volver al corte durante la misma sesión. |

Las rutas de ejecución se resuelven respecto de la ubicación del visor y pueden aparecer dentro de distintas salidas de `dist/`. La configuración local y los estudios quedan fuera de Git. [Fuentes y almacenamiento](../reference/SOURCES.md) · [Privacidad](../reference/SECURITY.md).

## Desarrollo, pruebas y estado de soporte

- **Archivos de la raíz.** `go.mod` declara el módulo `dicomviewer` y sus dependencias. En el inventario, las versiones declaradas son Go 1.27.4, Fyne 2.8.3 y godicom 0.40.0. `go.sum` verifica dependencias, `FyneApp.toml` define metadatos de la aplicación y `Makefile` reúne los comandos de desarrollo. `LICENSE` contiene la licencia. Los README en español e inglés son el inicio rápido.
- **Herramientas.** `scripts/build/` compila, audita, empaqueta y calcula SHA-256. `scripts/qa/` contiene verificaciones de escritorio, biblioteca, DICOMDIR y FAT32. `scripts/bench/` mide arranque, navegación y recursos. `scripts/fixtures/` genera datos de prueba. `scripts/tests/` verifica los scripts. `.github/workflows/` define la automatización del repositorio. [Catálogo de scripts](SCRIPTS.md).
- **Verificaciones.** Los archivos `*_test.go` acompañan a sus módulos. `testdata/` contiene fantomas y muestras de formatos, LUT y cabeceras. NATIVE8 es un fantoma de ocho grises para verificar un paquete extraído iniciándolo sin argumentos y seleccionando su serie en Mi biblioteca. Los resultados registrados están en `docs/evidence/`. [Guía de pruebas](TESTING.md).
- **Límites y pendientes.** La lectura principal es DICOM monocromo nativo de un fotograma, Implicit o Explicit VR Little Endian. MPR exige geometría explícita y rechaza pilas oblicuas. Con espaciado irregular se puede aceptar una vista aproximada. Hay evidencia de ejecución en Linux y ensayos de los binarios Windows bajo Wine. La validación nativa de Windows y macOS, las pruebas con medios físicos y las mediciones pendientes de recursos figuran en el tablero. [Estado del proyecto](../../boards.md).

Comandos desde la raíz del repositorio con las dependencias de desarrollo instaladas. [Entorno de compilación](BUILD.md).

```sh
make build
make run ARGS='testdata/dicom/NATIVE16'
go test -tags 'ci no_animations' ./...
go vet -tags 'ci no_animations' ./...
make test-scripts
```

`AGENTS.md` establece el orden de lectura para continuar el mantenimiento. Los identificadores REQ y sus criterios están en la especificación. El tablero registra los estados, resultados comprobados y bloqueos. [Instrucciones](../../AGENTS.md) · [Reglas técnicas](rules.md) · [Especificación](specify.md).

## Árbol de archivos y carpetas

Inventario del directorio de trabajo al 4 de diciembre de 2026. Contiene 584 archivos y 108 carpetas bajo la raíz. Incluye los cambios locales, los archivos ocultos y las salidas ignoradas por Git en `dist/`. `.git/` figura como una sola carpeta. Los archivos comprimidos se listan por su nombre.

```text
Estudios/
├── .git/
├── .github/
│   └── workflows/
│       └── verify.yml
├── assets/
│   ├── assets.go
│   ├── icon.ico
│   ├── icon.png
│   ├── THIRD_PARTY.txt
│   └── viewer.rc
├── cmd/
│   └── viewer/
│       └── main.go
├── dist/
│   ├── examples/
│   │   ├── Comparar-carpetas/
│   │   │   ├── studies/
│   │   │   │   ├── Serie A/
│   │   │   │   │   ├── Imagen 01
│   │   │   │   │   └── Imagen 02
│   │   │   │   └── Serie B/
│   │   │   │       └── Imagen 01
│   │   │   └── DICOMViewer
│   │   ├── DICOMViewer/
│   │   │   ├── studies/
│   │   │   │   └── DICOM/
│   │   │   │       └── IM000001
│   │   │   ├── DICOMViewer
│   │   │   └── README.txt
│   │   ├── MPR-ortogonal/
│   │   │   ├── studies/
│   │   │   │   └── DICOM/
│   │   │   │       ├── IM001
│   │   │   │       ├── IM002
│   │   │   │       ├── IM003
│   │   │   │       ├── IM004
│   │   │   │       ├── IM005
│   │   │   │       ├── IM006
│   │   │   │       ├── IM007
│   │   │   │       ├── IM008
│   │   │   │       ├── IM009
│   │   │   │       ├── IM010
│   │   │   │       ├── IM011
│   │   │   │       ├── IM012
│   │   │   │       ├── IM013
│   │   │   │       ├── IM014
│   │   │   │       ├── IM015
│   │   │   │       ├── IM016
│   │   │   │       ├── IM017
│   │   │   │       ├── IM018
│   │   │   │       ├── IM019
│   │   │   │       ├── IM020
│   │   │   │       ├── IM021
│   │   │   │       ├── IM022
│   │   │   │       ├── IM023
│   │   │   │       ├── IM024
│   │   │   │       ├── IM025
│   │   │   │       ├── IM026
│   │   │   │       ├── IM027
│   │   │   │       ├── IM028
│   │   │   │       ├── IM029
│   │   │   │       ├── IM030
│   │   │   │       ├── IM031
│   │   │   │       ├── IM032
│   │   │   │       ├── IM033
│   │   │   │       ├── IM034
│   │   │   │       ├── IM035
│   │   │   │       ├── IM036
│   │   │   │       ├── IM037
│   │   │   │       ├── IM038
│   │   │   │       ├── IM039
│   │   │   │       ├── IM040
│   │   │   │       ├── IM041
│   │   │   │       ├── IM042
│   │   │   │       ├── IM043
│   │   │   │       ├── IM044
│   │   │   │       ├── IM045
│   │   │   │       ├── IM046
│   │   │   │       ├── IM047
│   │   │   │       ├── IM048
│   │   │   │       ├── IM049
│   │   │   │       ├── IM050
│   │   │   │       ├── IM051
│   │   │   │       ├── IM052
│   │   │   │       ├── IM053
│   │   │   │       ├── IM054
│   │   │   │       ├── IM055
│   │   │   │       ├── IM056
│   │   │   │       ├── IM057
│   │   │   │       ├── IM058
│   │   │   │       ├── IM059
│   │   │   │       ├── IM060
│   │   │   │       ├── IM061
│   │   │   │       ├── IM062
│   │   │   │       ├── IM063
│   │   │   │       └── IM064
│   │   │   ├── DICOMViewer
│   │   │   └── README.txt
│   │   ├── Visor-Linux-x64-fantoma.zip
│   │   └── Visor-Windows-x86-fantoma.zip
│   ├── experimental-mpr3d/
│   │   ├── dicom-viewer
│   │   ├── preview-mpr2d.png
│   │   └── preview.png
│   ├── linux-386/
│   │   └── dicom-viewer
│   ├── linux-amd64/
│   │   ├── config/
│   │   │   ├── display.json
│   │   │   ├── patient-aliases.json
│   │   │   ├── recents.json
│   │   │   └── settings.json
│   │   ├── build.json
│   │   └── dicom-viewer
│   ├── linux-arm64/
│   │   └── dicom-viewer
│   ├── packages/
│   │   ├── config/
│   │   │   └── settings.json
│   │   ├── dicom-viewer-linux-386
│   │   ├── dicom-viewer-linux-amd64
│   │   ├── dicom-viewer-linux-arm64
│   │   ├── dicom-viewer-windows-386.exe
│   │   ├── dicom-viewer-windows-amd64.exe
│   │   └── manifest.json
│   ├── welcome-linux-amd64/
│   │   ├── config/
│   │   │   ├── recents.json
│   │   │   └── settings.json
│   │   └── dicom-viewer
│   ├── windows-386/
│   │   ├── build.json
│   │   └── dicom-viewer.exe
│   ├── windows-amd64/
│   │   ├── build.json
│   │   └── dicom-viewer.exe
│   └── SHA256SUMS.txt
├── docs/
│   ├── development/
│   │   ├── ARCHITECTURE.md
│   │   ├── BUILD.md
│   │   ├── INVENTARIO.md
│   │   ├── MAINTENANCE.md
│   │   ├── PERFORMANCE.md
│   │   ├── rules.md
│   │   ├── SCRIPTS.md
│   │   ├── specify.md
│   │   └── TESTING.md
│   ├── evidence/
│   │   ├── 2026-12-02-maint004/
│   │   │   ├── artifacts-SHA256SUMS.txt
│   │   │   ├── audit.log
│   │   │   ├── display.json
│   │   │   ├── final2-gui.log
│   │   │   ├── linux-final.log
│   │   │   ├── navigation.json
│   │   │   ├── packages-manifest.json
│   │   │   ├── README.md
│   │   │   ├── records-SHA256SUMS.txt
│   │   │   ├── source-metrics.json
│   │   │   ├── startup.csv
│   │   │   └── wine-retry.log
│   │   ├── 2026-12-02-opt001/
│   │   │   ├── baseline/
│   │   │   │   ├── build.json
│   │   │   │   ├── catalog.txt
│   │   │   │   ├── navigation.json
│   │   │   │   ├── run.log
│   │   │   │   └── startup.csv
│   │   │   ├── candidate/
│   │   │   │   ├── build.json
│   │   │   │   ├── catalog.txt
│   │   │   │   ├── navigation.json
│   │   │   │   ├── package-destination-guard.log
│   │   │   │   ├── release-attempt.log
│   │   │   │   ├── release-wine-filter-rejection.log
│   │   │   │   ├── startup.csv
│   │   │   │   ├── wine-filter-rejection.log
│   │   │   │   └── wine-picker-rejection.log
│   │   │   ├── final/
│   │   │   │   ├── build.json
│   │   │   │   ├── catalog.txt
│   │   │   │   ├── continuity.json
│   │   │   │   ├── navigation.json
│   │   │   │   ├── race-refinement.txt
│   │   │   │   ├── race.txt
│   │   │   │   ├── run.log
│   │   │   │   ├── startup.csv
│   │   │   │   ├── tests-ci.txt
│   │   │   │   ├── verify-gui.log
│   │   │   │   ├── vet.txt
│   │   │   │   └── wine-tests.log
│   │   │   ├── artifacts-SHA256SUMS.txt
│   │   │   ├── audit.log
│   │   │   ├── catalog-probe.go.txt
│   │   │   ├── comparison.json
│   │   │   ├── environment.json
│   │   │   ├── packages-manifest.json
│   │   │   ├── published.json
│   │   │   ├── README.md
│   │   │   ├── records-SHA256SUMS.txt
│   │   │   ├── release.log
│   │   │   ├── tests-native-linux.txt
│   │   │   ├── tests-packages.txt
│   │   │   └── tests-scripts.txt
│   │   ├── 2026-12-03-board-followup/
│   │   │   ├── derived-right-1.txt
│   │   │   ├── derived-right-2.txt
│   │   │   ├── derived-unknown-1.txt
│   │   │   ├── derived-unknown-2.txt
│   │   │   ├── dicomdir.txt
│   │   │   ├── heap-difference-before.txt
│   │   │   ├── kde-viewport.txt
│   │   │   ├── race.txt
│   │   │   ├── README.md
│   │   │   ├── SHA256SUMS.txt
│   │   │   ├── stress-100.txt
│   │   │   ├── suite-linux.txt
│   │   │   └── suite-wine386.txt
│   │   ├── 2026-12-03-mpr-memory/
│   │   │   ├── bench-after.txt
│   │   │   ├── bench-before.txt
│   │   │   ├── heap-samples.txt
│   │   │   ├── mpr-pixel-comparison.txt
│   │   │   ├── README.md
│   │   │   └── stress-gomemlimit-100.txt
│   │   ├── 2026-12-03-mpr-split/
│   │   │   ├── README.md
│   │   │   └── viewport.txt
│   │   ├── 2026-12-03-qa001/
│   │   │   ├── benchmark-status.txt
│   │   │   ├── continuity.json
│   │   │   ├── debian-offline.txt
│   │   │   ├── display.json
│   │   │   ├── fat32.txt
│   │   │   ├── iod-coronal-2022.txt
│   │   │   ├── iod-sagital-2022.txt
│   │   │   ├── navigation.json
│   │   │   ├── packages-five.txt
│   │   │   ├── README.md
│   │   │   ├── SHA256SUMS.txt
│   │   │   ├── sources.json
│   │   │   ├── startup.csv
│   │   │   ├── stress-100.txt
│   │   │   ├── suite-linux-status.txt
│   │   │   └── suite-wine-status.txt
│   │   ├── 2026-12-03-resources/
│   │   │   ├── idle-intel.txt
│   │   │   ├── navigation-continuity.json
│   │   │   ├── navigation-latency.json
│   │   │   ├── README.md
│   │   │   ├── stress-final-100.txt
│   │   │   ├── stress-hud-100.txt
│   │   │   └── stress-idle-30s.txt
│   │   ├── 2026-12-03-series-search/
│   │   │   ├── bench-after.txt
│   │   │   ├── bench-before.txt
│   │   │   ├── README.md
│   │   │   ├── regression-before.txt
│   │   │   ├── stress-after-100.txt
│   │   │   ├── stress-after-20.txt
│   │   │   ├── stress-before-20.txt
│   │   │   ├── stress-fyne-cache-15s.txt
│   │   │   └── stress-low-power-20.txt
│   │   ├── 2026-12-03-welcome/
│   │   │   └── README.md
│   │   ├── 2026-12-04-maint007/
│   │   │   └── README.md
│   │   ├── 2026-12-04-mpr012/
│   │   │   └── README.md
│   │   ├── 2026-12-04-mpr013/
│   │   │   └── README.md
│   │   ├── benchmarks/
│   │   │   ├── arranque-biblioteca-nvme.csv
│   │   │   ├── consumo-100-ciclos.csv
│   │   │   ├── display-go-bench.txt
│   │   │   ├── display-resources.json
│   │   │   ├── README.md
│   │   │   ├── source-go-bench.txt
│   │   │   ├── source-navigation.json
│   │   │   ├── source-selector-bench.txt
│   │   │   ├── source-startup.csv
│   │   │   ├── source-strategies.json
│   │   │   └── worker-queue-bench.txt
│   │   └── 2026-11-29-fat32.md
│   ├── reference/
│   │   ├── COMPATIBILITY.md
│   │   ├── DICOM_SUPPORT.md
│   │   ├── PORTABILITY.md
│   │   ├── SECURITY.md
│   │   └── SOURCES.md
│   ├── user/
│   │   ├── DISPLAY.md
│   │   ├── GUIDE.en.md
│   │   ├── GUIDE.es.md
│   │   └── MPR.md
│   ├── CHANGELOG.md
│   └── README.md
├── internal/
│   ├── app/
│   │   ├── library/
│   │   │   ├── import.go
│   │   │   └── selection.go
│   │   ├── session/
│   │   │   ├── catalog.go
│   │   │   ├── catalog_test.go
│   │   │   ├── images.go
│   │   │   └── images_test.go
│   │   └── worker/
│   │       ├── prefetch.go
│   │       ├── render_request.go
│   │       ├── worker.go
│   │       └── worker_test.go
│   ├── domain/
│   │   ├── dicom/
│   │   │   ├── directory.go
│   │   │   ├── display_test.go
│   │   │   ├── file_bench_test.go
│   │   │   ├── file_test.go
│   │   │   └── read.go
│   │   ├── imaging/
│   │   │   ├── build_bench_test.go
│   │   │   ├── color_table.go
│   │   │   ├── engine.go
│   │   │   ├── engine_test.go
│   │   │   ├── image.go
│   │   │   ├── image_test.go
│   │   │   ├── memory.go
│   │   │   ├── palette.go
│   │   │   ├── presentation.go
│   │   │   └── window_limits.go
│   │   ├── measurement/
│   │   │   ├── lifecycle_test.go
│   │   │   ├── measurement.go
│   │   │   ├── measurement_test.go
│   │   │   ├── store.go
│   │   │   └── store_test.go
│   │   ├── mpr/
│   │   │   ├── geometry.go
│   │   │   ├── state.go
│   │   │   ├── uids.go
│   │   │   ├── volume.go
│   │   │   └── zoom_test.go
│   │   ├── presets/
│   │   │   ├── resources/
│   │   │   │   ├── luts/
│   │   │   │   │   ├── Fire.lut
│   │   │   │   │   ├── Gray.lut
│   │   │   │   │   ├── Hot Iron.lut
│   │   │   │   │   ├── Ice.lut
│   │   │   │   │   └── Rainbow.lut
│   │   │   │   └── presets.json
│   │   │   ├── catalog.go
│   │   │   ├── catalog_test.go
│   │   │   └── palette.go
│   │   └── viewport/
│   │       ├── color.go
│   │       ├── color_test.go
│   │       ├── display_bench_test.go
│   │       ├── geometry.go
│   │       ├── geometry_test.go
│   │       ├── orientation.go
│   │       └── render.go
│   ├── infra/
│   │   ├── archive/
│   │   │   ├── directory.go
│   │   │   ├── zip.go
│   │   │   ├── zip64_test.go
│   │   │   └── zip_test.go
│   │   ├── cache/
│   │   │   ├── mprcache/
│   │   │   │   ├── build_test.go
│   │   │   │   ├── cache.go
│   │   │   │   ├── derived.go
│   │   │   │   ├── display_test.go
│   │   │   │   ├── mpr_test.go
│   │   │   │   └── presentation_test.go
│   │   │   ├── cache.go
│   │   │   ├── cache_test.go
│   │   │   ├── metadata.go
│   │   │   └── metadata_test.go
│   │   ├── config/
│   │   │   ├── config.go
│   │   │   ├── config_test.go
│   │   │   ├── display.go
│   │   │   ├── display_test.go
│   │   │   ├── drive_windows_test.go
│   │   │   ├── palettes.go
│   │   │   ├── palettes_test.go
│   │   │   ├── patient_aliases.go
│   │   │   ├── patient_aliases_test.go
│   │   │   ├── recents.go
│   │   │   ├── recents_test.go
│   │   │   ├── session.go
│   │   │   ├── session_test.go
│   │   │   └── writer_test.go
│   │   ├── dicomfile/
│   │   │   ├── file.go
│   │   │   └── read_test.go
│   │   ├── filesystem/
│   │   │   ├── hidden_test.go
│   │   │   ├── identity.go
│   │   │   ├── manager.go
│   │   │   ├── order.go
│   │   │   ├── refinement_test.go
│   │   │   ├── scan.go
│   │   │   ├── scan_test.go
│   │   │   ├── series.go
│   │   │   └── source_path.go
│   │   ├── platform/
│   │   │   ├── disk_darwin.go
│   │   │   ├── disk_linux.go
│   │   │   ├── disk_windows.go
│   │   │   ├── hidden.go
│   │   │   ├── hidden_darwin.go
│   │   │   ├── hidden_unix.go
│   │   │   ├── hidden_windows.go
│   │   │   ├── locations.go
│   │   │   ├── locations_darwin.go
│   │   │   ├── locations_linux.go
│   │   │   ├── locations_linux_test.go
│   │   │   ├── locations_windows.go
│   │   │   ├── private_unix.go
│   │   │   └── private_windows.go
│   │   ├── source/
│   │   │   ├── source.go
│   │   │   ├── temp.go
│   │   │   └── temp_test.go
│   │   └── transfer/
│   │       ├── export.go
│   │       ├── import.go
│   │       ├── media_test.go
│   │       ├── message.go
│   │       ├── message_test.go
│   │       ├── message_unix.go
│   │       ├── message_windows.go
│   │       ├── message_windows_test.go
│   │       ├── package.go
│   │       ├── remove.go
│   │       ├── source_metrics_test.go
│   │       ├── transfer_test.go
│   │       └── volume_linux_test.go
│   ├── shared/
│   │   ├── help/
│   │   │   ├── delay.go
│   │   │   └── delay_test.go
│   │   ├── i18n/
│   │   │   ├── dictionaries.json
│   │   │   ├── i18n.go
│   │   │   └── i18n_test.go
│   │   └── stream/
│   │       └── prefix.go
│   ├── ui/
│   │   ├── home/
│   │   │   ├── browser/
│   │   │   │   ├── bench_test.go
│   │   │   │   ├── card.go
│   │   │   │   ├── choices.go
│   │   │   │   ├── model.go
│   │   │   │   ├── model_test.go
│   │   │   │   ├── sidebar.go
│   │   │   │   └── virtual.go
│   │   │   ├── library/
│   │   │   │   ├── catalog_tree.go
│   │   │   │   ├── controller.go
│   │   │   │   ├── folder_choices.go
│   │   │   │   ├── folder_layout.go
│   │   │   │   ├── library.go
│   │   │   │   ├── library_export.go
│   │   │   │   ├── library_import.go
│   │   │   │   └── library_menu.go
│   │   │   ├── mpr/
│   │   │   │   ├── mpr_context.go
│   │   │   │   ├── mpr_pane.go
│   │   │   │   ├── mpr_projection.go
│   │   │   │   ├── mpr_render.go
│   │   │   │   ├── mpr_view.go
│   │   │   │   ├── mpr_zoom.go
│   │   │   │   ├── projection.go
│   │   │   │   ├── projection_test.go
│   │   │   │   └── references.go
│   │   │   ├── shell/
│   │   │   │   ├── activity.go
│   │   │   │   ├── activity_test.go
│   │   │   │   ├── annotations_test.go
│   │   │   │   ├── catalog_index.go
│   │   │   │   ├── clinical_test.go
│   │   │   │   ├── continuous_test.go
│   │   │   │   ├── controls.go
│   │   │   │   ├── descriptive_controls.go
│   │   │   │   ├── desktop.go
│   │   │   │   ├── desktop_catalog.go
│   │   │   │   ├── desktop_footer.go
│   │   │   │   ├── desktop_layout.go
│   │   │   │   ├── desktop_lifecycle.go
│   │   │   │   ├── desktop_navigation.go
│   │   │   │   ├── desktop_resources.go
│   │   │   │   ├── desktop_scan.go
│   │   │   │   ├── desktop_status.go
│   │   │   │   ├── desktop_structure_test.go
│   │   │   │   ├── desktop_surface.go
│   │   │   │   ├── desktop_test.go
│   │   │   │   ├── desktop_toolbar.go
│   │   │   │   ├── display_preferences.go
│   │   │   │   ├── filmstrip_selection.go
│   │   │   │   ├── folder_layout.go
│   │   │   │   ├── folders_test.go
│   │   │   │   ├── help.go
│   │   │   │   ├── help_layer.go
│   │   │   │   ├── hidden_windows_test.go
│   │   │   │   ├── home.go
│   │   │   │   ├── home_model_test.go
│   │   │   │   ├── home_test.go
│   │   │   │   ├── image_adapter.go
│   │   │   │   ├── image_display_test.go
│   │   │   │   ├── image_presentation.go
│   │   │   │   ├── image_sync.go
│   │   │   │   ├── interaction_test.go
│   │   │   │   ├── language_measurement_test.go
│   │   │   │   ├── launcher.go
│   │   │   │   ├── launcher_test.go
│   │   │   │   ├── library_adapter.go
│   │   │   │   ├── library_test.go
│   │   │   │   ├── localization.go
│   │   │   │   ├── marks_test.go
│   │   │   │   ├── measurement_sync.go
│   │   │   │   ├── mpr_actions.go
│   │   │   │   ├── mpr_adapter.go
│   │   │   │   ├── mpr_lifecycle.go
│   │   │   │   ├── mpr_tab.go
│   │   │   │   ├── mpr_test.go
│   │   │   │   ├── optimization_test.go
│   │   │   │   ├── pane_host.go
│   │   │   │   ├── panel_layout_test.go
│   │   │   │   ├── patient_tab_bar.go
│   │   │   │   ├── patient_tabs.go
│   │   │   │   ├── picker.go
│   │   │   │   ├── refinement_test.go
│   │   │   │   ├── render_publish.go
│   │   │   │   ├── series_test.go
│   │   │   │   ├── series_thumbnails.go
│   │   │   │   ├── start_panel.go
│   │   │   │   ├── storage_test.go
│   │   │   │   ├── surface_test.go
│   │   │   │   ├── tutorial.go
│   │   │   │   ├── view_lifecycle.go
│   │   │   │   ├── welcome_adapter.go
│   │   │   │   ├── welcome_comparison.go
│   │   │   │   └── welcome_patient_test.go
│   │   │   └── viewer2d/
│   │   │       ├── hud/
│   │   │       │   ├── dicom_metadata.go
│   │   │       │   ├── hud_test.go
│   │   │       │   ├── viewport_overlay.go
│   │   │       │   └── voi.go
│   │   │       ├── marks/
│   │   │       │   ├── annotations.go
│   │   │       │   └── objects.go
│   │   │       ├── pane/
│   │   │       │   ├── annotations.go
│   │   │       │   ├── display_change.go
│   │   │       │   ├── folder_navigation.go
│   │   │       │   ├── measurement_controls.go
│   │   │       │   ├── measurement_session.go
│   │   │       │   ├── pane.go
│   │   │       │   ├── pane_context.go
│   │   │       │   ├── pane_input.go
│   │   │       │   ├── pane_marks.go
│   │   │       │   ├── pane_render.go
│   │   │       │   ├── prefetch.go
│   │   │       │   ├── render_request.go
│   │   │       │   └── viewport_hud.go
│   │   │       ├── filmstrip.go
│   │   │       ├── image_controls.go
│   │   │       ├── image_dialogs.go
│   │   │       ├── image_toolbar.go
│   │   │       ├── presentation.go
│   │   │       └── preset_actions.go
│   │   ├── shared/
│   │   │   ├── components/
│   │   │   │   ├── activation_list.go
│   │   │   │   ├── close_button.go
│   │   │   │   ├── dicom_text.go
│   │   │   │   ├── icons.go
│   │   │   │   ├── menu.go
│   │   │   │   ├── pill_button.go
│   │   │   │   └── scroll_viewport.go
│   │   │   ├── picker/
│   │   │   │   ├── picker.go
│   │   │   │   └── row.go
│   │   │   └── theme/
│   │   │       ├── classic.go
│   │   │       ├── colors.go
│   │   │       ├── desktop.go
│   │   │       └── sidebar.go
│   │   ├── welcome/
│   │   │   ├── patient/
│   │   │   │   ├── demographic.go
│   │   │   │   ├── demographic_test.go
│   │   │   │   └── identity.go
│   │   │   ├── recents/
│   │   │   │   ├── comparison.go
│   │   │   │   ├── previews.go
│   │   │   │   ├── recent_editor.go
│   │   │   │   ├── recent_icons.go
│   │   │   │   ├── recents.go
│   │   │   │   └── snapshot.go
│   │   │   ├── adapter.go
│   │   │   ├── build.go
│   │   │   ├── demographic.go
│   │   │   ├── demographic_test.go
│   │   │   ├── group_test.go
│   │   │   ├── launcher.go
│   │   │   ├── menus.go
│   │   │   ├── model.go
│   │   │   ├── patient.go
│   │   │   ├── previews.go
│   │   │   ├── recent_editor.go
│   │   │   ├── recents.go
│   │   │   ├── screen.go
│   │   │   ├── snapshot.go
│   │   │   ├── theme.go
│   │   │   └── widgets.go
│   │   └── ui.go
│   └── architecture_test.go
├── scripts/
│   ├── bench/
│   │   ├── __pycache__/
│   │   │   └── common.cpython-315.pyc
│   │   ├── bench-display-resources.py
│   │   ├── bench-library-startup.py
│   │   ├── bench-navigation.py
│   │   ├── bench-sources.py
│   │   └── common.py
│   ├── build/
│   │   ├── artifacts.py
│   │   ├── audit.sh
│   │   ├── build.ps1
│   │   ├── build.sh
│   │   ├── checksums.sh
│   │   ├── clean.sh
│   │   ├── distclean.sh
│   │   ├── notices.py
│   │   └── package.sh
│   ├── fixtures/
│   │   ├── generate-fixtures.py
│   │   └── stress-fixtures.py
│   ├── qa/
│   │   ├── __pycache__/
│   │   │   ├── desktop.cpython-315.pyc
│   │   │   └── frame.cpython-315.pyc
│   │   ├── check-fileset.py
│   │   ├── check-library-frame.py
│   │   ├── desktop.py
│   │   ├── frame.py
│   │   ├── open-welcome-folder.sh
│   │   ├── run_gui.py
│   │   ├── smoke-library.sh
│   │   ├── smoke.sh
│   │   ├── stress-gui.sh
│   │   ├── stress.py
│   │   └── test-fat32.sh
│   └── tests/
│       ├── __pycache__/
│       │   └── test_scripts.cpython-315.pyc
│       └── test_scripts.py
├── testdata/
│   ├── dicom/
│   │   ├── DICOMDIR
│   │   ├── expected.json
│   │   ├── NATIVE16
│   │   └── NATIVE8
│   ├── lut/
│   │   ├── ASPECT
│   │   ├── DEFLATED
│   │   ├── DETECTOR
│   │   ├── expected.json
│   │   └── MODVOI
│   └── metadata/
│       ├── long-header
│       └── short-header
├── .gitignore
├── AGENTS.md
├── boards.md
├── FyneApp.toml
├── go.mod
├── go.sum
├── LICENSE
├── Makefile
├── README.en.md
├── README.md
└── welcome nuevo.png
```
