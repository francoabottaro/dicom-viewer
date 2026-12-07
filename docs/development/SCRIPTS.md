# Herramientas de desarrollo · REQ-020–026,040,046,054

Las herramientas viven en scripts/build, scripts/qa, scripts/bench, scripts/fixtures y scripts/tests. Ejecute los comandos desde la raíz del repositorio. Los scripts no forman parte del runtime del visor. Requieren Python 3.11 o posterior; los Bash requieren bash y las herramientas específicas indicadas. `make test-scripts` ejecuta las regresiones con biblioteca estándar Python y bash, sin abrir ventanas ni montar dispositivos.

## Compilación y distribución · build/

| Script | Entrada | Resultado / dependencias |
|---|---|---|
| build.sh | SO y arquitectura, por ejemplo linux amd64 o windows 386 | Ejecutable o bundle y build.json; Go, compilador C y bibliotecas del destino. Windows usa MinGW/windres, macOS SDK Apple/Fyne CLI. |
| build.ps1 | -Arch 386 o amd64 | Equivalente Windows desde PowerShell, MinGW y Python disponibles en PATH. |
| audit.sh | Destinos opcionales, por ejemplo linux-amd64 windows-386 | Rechaza ausencia/cambio de artefactos; verifica identidad Go, dependencias y recursos. Usa file, readelf, objdump u otool según destino. |
| package.sh | Destinos opcionales | Publica paquetes y packages/manifest.json; macOS requiere ditto. |
| checksums.sh | --include-examples opcional | SHA256SUMS.txt sólo para los artefactos del manifiesto verificado y sus originales. |
| clean.sh | Sin argumentos | Retira cobertura/perfiles conocidos; conserva dist y estudios. |
| distclean.sh | Sin argumentos | Retira explícitamente ejecutables, paquetes, registros y checksums conocidos; conserva studies/config/cache y datos ajenos. |
| notices.py | go.mod/go.sum y caché de módulos | Genera assets/THIRD_PARTY.txt atómicamente; falla si falta una licencia esperada. |

`artifacts.py` es el inventario compartido. build.json registra SHA-256 de las fuentes y archivos producidos; empaquetar exige que todos los destinos coincidan con las fuentes actuales. No se admiten silenciosamente binarios antiguos sin registro: reconstruya los destinos elegidos. El manifiesto enumera exclusivamente la selección; otros archivos históricos pueden permanecer en dist/packages pero no se incluyen en sus hashes ni deben distribuirse como parte de esa selección. Un cambio posterior de binario/paquete invalida la generación de checksums. Los hashes detectan cambios, no autentican al distribuidor.

```sh
make build-linux-amd64
make audit-deps package TARGETS=linux-amd64
make checksums
make clean
# Sólo para retirar también los artefactos conocidos de distribución:
make distclean
```

`DICOM_DIST_DIR` cambia el destino de build.sh/build.ps1. Los otros comandos admiten `--dist /ruta/de/prueba` para no tocar dist durante verificaciones. `make checksums CHECKSUM_ARGS=--include-examples` exige ambos ZIP de muestra y comprueba que contienen exactamente los ejecutables Linux amd64 y Windows386 del manifiesto; no incluye ZIP antiguos por su mera presencia.

## Interfaz y validación · qa/

| Script | Uso y dependencias |
|---|---|
| smoke.sh | BINARIO [ARGUMENTOS]; ventana/acciones básicas. |
| smoke-library.sh | CAPTURA.png [wine] EJECUTABLE; arranque sin argumentos, selección Mi biblioteca y contraste NATIVE8 en el viewport. |
| open-welcome-folder.sh | VENTANA CARPETA; helper interno de selector sobre una ventana ya identificada. |
| check-library-frame.py | CAPTURA [--viewport X Y W H]; compara los ocho grises en la región clínica, excluye tarjetas y patrones de ancho de miniatura. |
| stress-gui.sh | BINARIO CARPETA_SINTÉTICA; verifica las cuatro identidades por píxeles antes de medir memoria y después de cada ciclo. |
| check-fileset.py | CARPETA_FILESET; pydicom independiente, estructura/referencias/UID/hashes, también con Python -O. |
| test-fat32.sh | BINARIO_TEST ZIP; exclusivamente runner Linux desechable, sudo, dosfstools, util-linux y unzip. Monta sólo su imagen nueva y ejecuta transferencias como usuario ordinario. |

Los harness de interfaz usan X11/Xvfb, xauth, xdotool e ImageMagick, rutas absolutas y un display privado sin visores previos. `run_gui.py`, `desktop.py`, `frame.py` y `stress.py` son helpers compartidos. Se vincula la ventana al PID/descendientes; Wine sólo admite una ventana nueva inequívoca en un display inicialmente vacío. Nunca se selecciona una ventana preexistente sólo por título. El cierre intenta WM_DELETE_WINDOW, espera acotada, SIGTERM y SIGKILL si fuera necesario, y recoge el hijo. En Linux las preferencias Fyne se aíslan mediante XDG. Wine requiere un WINEPREFIX dedicado a pruebas, porque Windows no usa XDG. Use paquetes/bibliotecas sintéticas descartables, ya que las preferencias portables junto al ejecutable siguen perteneciendo a ese paquete.

El perfil calibrado es FYNE_SCALE=1, escritorio inicial960×640 y barra lateral inicial. El comparador recibe una región clínica conservadora o una región explícita; rechaza ventanas pequeñas en lugar de buscar por toda la pantalla. Cambiar tema, escala o estructura exige verificar el perfil. Las coordenadas quedan centralizadas y se confirman con píxeles. El estrés requiere fixtures nuevos con PatientID STRESS000001–4 y marcadores centrales distintos; las filas antiguas sin marcador no producen evidencia válida.

```sh
xvfb-run -a -s '-screen 0 1440x1000x24 -nolisten tcp' \
  bash scripts/qa/smoke-library.sh /tmp/visor-prueba.png /ruta/absoluta/paquete/DICOMViewer
python3 -B scripts/qa/check-library-frame.py /tmp/visor-prueba.png
python3 scripts/fixtures/stress-fixtures.py /ruta/nueva/fantomas
DICOM_STRESS_CYCLES=100 xvfb-run -a -s '-screen 0 1440x1000x24 -nolisten tcp' \
  bash scripts/qa/stress-gui.sh /ruta/absoluta/visor /ruta/nueva/fantomas
```

El estrés espera el primer render antes de enviar acciones y necesita además pydicom y NumPy. `DICOM_QA_FAILURE_DIR` conserva diagnósticos del harness si falla. `DICOM_STRESS_FRAMEBUFFER` conserva capturas en la ruta elegida; los contadores cgroup se identifican como grupales, no RSS exclusivo del visor. No genera imágenes bajo docs. [Ensayo FAT32 y límites](../evidence/2026-11-29-fat32.md).

## Medición · bench/

| Script | Evidencia |
|---|---|
| bench-display-resources.py | BINARIO_TEST --output JSON [--runs N] [--timeout SEGUNDOS]; cuatro benchmarks esperados con iteraciones/ns/op/B/op/allocs, CPU y RSS wait4 Linux. PASS sin métricas no es válido. |
| bench-sources.py | BINARIO_TEST ZIP... --output JSON [--scratch-parent RUTA] [--runs N] [--timeout SEGUNDOS]; demanda/extracción con un único SOURCE_METRICS por ejecución. |
| bench-library-startup.py | VISOR SCRATCH_PARENT [--runs N] [--studies 0 100 1000] [--compare VISOR_ANTERIOR]; CSV de arranque/selección, caché controlada con fincore y geometría observada. |
| bench-navigation.py | VISOR --output JSON [--runs N] [--scratch-parent RUTA] [--verify-continuity]; carpetas/Store/Deflate, navegación verificada y CPU en reposo. La opción adicional rechaza píxeles vacíos/intermedios inesperados entre cortes. ZIP de corpus ordenado para seleccionar el mismo primer corte. |

`common.py` limita procesos de medición, recoge CPU/RSS y publica informes JSON completos atómicamente. Los harness gráficos tienen esperas acotadas y usan el mismo cierre de ventana. Los dos benchmarks gráficos requieren pydicom, NumPy, python-xlib y herramientas X11; arranque necesita Linux fincore/posix_fadvise. No mezcle suites/compilaciones concurrentes con mediciones que se vayan a comparar. Un timeout, corpus inválido o resultado incompleto termina con error; no sustituye un informe previo. Los ensayos cortos de regresión no renuevan cifras históricas de rendimiento.

## Datos sintéticos · fixtures/

`generate-fixtures.py` regenera deliberadamente los fixtures versionados y sus oráculos pydicom/NumPy; revise su diff y ejecute las regresiones antes de aceptarlo. `stress-fixtures.py` exige una carpeta nueva y genera cuatro radiografías3000² con marcadores verificables. No se ejecutan generadores sobre estudios médicos.

## Pruebas de las herramientas

```sh
make test-scripts
```

Las regresiones REQ-022/024/026/033/040/054 cubren falsos positivos de miniatura/PASS, artefactos ausentes/alterados, mezcla de snapshots, límites de rutas, conservación de datos al limpiar, procesos bloqueados, ventanas ajenas y validación File-set bajo -O. Las pruebas de píxeles y control de validación no requieren librerías médicas; la interoperabilidad real con pydicom, montajes y ejecución GUI se registran por separado en [verificación](TESTING.md).

OPT-001 añade la regresión del descendiente que ignora TERM después de morir el padre. `--verify-continuity` se ejecuta por separado de las comparaciones de tiempo: añade muestreo X11 de una región clínica uniforme y exige únicamente píxeles de la imagen anterior o la nueva. No certifica ausencia de parpadeo en cada píxel de un monitor físico.

El smoke bajo Wine requiere también xclip en el display privado para comprobar que el selector llegó a la carpeta sintética solicitada. En Linux y Wine, el smoke elige Mi biblioteca explícitamente como primera opción. El benchmark de arranque conserva su secuencia de medición anterior.

El ensayo FAT32 ubica los archivos de prueba y destinos de transferencia en el volumen montado. El directorio temporal del sistema permanece en un medio que admite permisos privados para probar también ZIP Deflate.
