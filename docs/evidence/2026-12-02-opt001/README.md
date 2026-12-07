# Optimización y continuidad · OPT-001 · 2026-12-02

REQ-014,017,019–024,040,042,050,054,064,070. Comparación del binario anterior y el final; [entorno e identidad de fuentes](environment.json), [resumen calculado](comparison.json). La huella del binario anterior se contrastó con las fuentes antes de editar. Los ejecutables y estudios no se incorporan a esta evidencia.

## Método y límites

Pentium Gold G6405, Fedora45/Linux amd64, Go1.27.4, Fyne2.8.3, Xvfb/Mesa software y NVMe. Escritorio interactivo: hay dispersión y las diferencias pequeñas no establecen una mejora estadística. No se ejecutaron suites/compilaciones propias durante cada tanda comparativa. Se conservaron binario y configuración/corpus sintéticos separados. El contenedor Linux/MinGW se usó para compilar/auditar, sin atribuir sus resultados a Windows/macOS nativos.

Sonda del motor con100/1000/10000 elementos de una serie, cinco repeticiones de200ms, ns/op/B/op/allocs. El lookup final reutiliza el índice; su construcción no es gratuita y se muestra separadamente. Bytes/op son asignaciones acumuladas, no RSS. La sonda idéntica se conserva como [texto Go](catalog-probe.go.txt); se ejecutó mediante overlay temporal del paquete desktop con -tags ci, -run '^$', -bench '^BenchmarkReview', -benchtime=200ms, -count=5 y -benchmem. Los logs conservan las cifras individuales: [antes](baseline/catalog.txt), [final](final/catalog.txt).

|Caso|Antes ms/op|Final ms/op|Antes B/op|Final B/op|
|---|---:|---:|---:|---:|
|NextSeries/1000|3.311838|0.000553|4031434|52|
|NextSeries/10000|46.494090|0.000527|56100777|87|
|BuildSeries/10000|40.823194|27.663453|55620978|13959526|

Navegación: carpeta, ZIP Store y Deflate, tres procesos por origen con veinte transiciones cada uno y píxeles verificados. La tabla usa mediana de las medianas por proceso. Arranque:0/100/1000 estudios, tres repeticiones frío/caliente, páginas comprobadas con fincore;0 usa biblioteca vacía. Los tiempos gráficos incluyen lanzamiento/entrada/sondeo y, al seleccionar, el flujo de bienvenida; no son FPS de pantalla física. Son los mismos harness, argumentos y corpus en ambas versiones.

|Escenario|Antes ms|Final ms|Variación|
|---|---:|---:|---:|
|Navegación native|84.69|66.84|-21.1%|
|Navegación Store|116.73|65.92|-43.5%|
|Navegación Deflate|90.17|67.82|-24.8%|
|Arranque/selección 0/empty|334.5|229.9|-31.3%|
|Arranque/selección 100/cold|1861.2|1732.7|-6.9%|
|Arranque/selección 100/warm|1855.7|2159.6|+16.4%|
|Arranque/selección 1000/cold|3902.9|2839.4|-27.2%|
|Arranque/selección 1000/warm|3754.9|2555.8|-31.9%|

Variación negativa significa menos tiempo. Se conservan las regresiones/dispersión observadas; no se afirma aceleración universal. RSS y máximos están en CSV/JSON originales y comparison.json; no se confundieron con B/op ni se cumplen por ello todos los presupuestos globales. Los objetivos de80MB en reposo y50ms de interacción continúan sin certificarse en este escritorio software. No se extrapola a HDD, USB o hardware modesto físico.

## Continuidad y comportamiento

La prueba adicional con --verify-continuity pasó60 transiciones y1355 muestras de una región clínica uniforme entre cortes; sólo aceptó píxeles de la imagen anterior o la nueva. [Registro](final/continuity.json). Se ejecutó aparte de la comparación temporal porque añade trabajo de muestreo. No certifica ausencia de parpadeo en cada píxel de un monitor físico.


Suite/vet ci completos, suite Linux con bibliotecas nativas y race UI/session/config pasan; tras extraer GroupSeries se repitieron suite/vet y race focal. Regresiones nuevas de índice/orígenes/orden, raster estable,10000 cortes virtuales, reutilización MPR y cierre, borrador y JSON pasan. Dieciséis pruebas Python incluyen el descendiente que ignora TERM. Siete regresiones Windows386/Wine pasan; X connection broken después de PASS corresponde al cierre de Xvfb y el log termina WINE_TEST_EXIT=0. La tanda gráfica final termina FINAL_EXIT=0 y los dos paquetes nuevos extraídos Unicode/noargs/Mi biblioteca confirman los ocho grises de NATIVE8; GUI_VERIFY_EXIT=0. El estrés funcional de tres ciclos verificó cuatro imágenes3000² antes y después, sin convertir sus cifras en benchmark comparativo.

Tres ejecutables Linuxamd64/Windows386/Windowsamd64, paquetes y ejemplos se reconstruyeron y auditaron. Ocho SHA correctos; se actualizaron16 salidas locales conocidas mediante reemplazo por archivo, incluidas tres copias de demostración Linux, preservando estudios/configuración y sin cerrar el visor del usuario. Los demás artefactos experimentales conservan su revisión previa y no integran el manifiesto seleccionado de esta entrega. Las copias anteriores se guardaron fuera de docs. Un proceso ya abierto necesita reiniciarse para cargar el ejecutable nuevo.

## Registros y reproducción

[Antes](baseline/run.log), [final](final/run.log), [suite ci](final/tests-ci.txt), [suite Linux](tests-native-linux.txt), [race](final/race.txt), [race focal final](final/race-refinement.txt), [scripts](tests-scripts.txt), [Wine](final/wine-tests.log), [GUI portable](final/verify-gui.log), [auditoría](audit.log), [manifiesto](packages-manifest.json), [hashes de artefactos](artifacts-SHA256SUMS.txt) y [publicación](release.log). Los hashes de artefactos describen aquellos ejecutables externos, no los datos de este directorio.

candidate/ conserva mediciones del primer candidato y logs de intentos de automatización/publicación posteriores. Su build.json identifica sólo aquellas mediciones iniciales, no todos los intentos registrados; no se mezcla con final/. package-destination-guard.log/release-attempt.log registran un intento que rechazó reutilizar un nombre de ZIP existente en el laboratorio. Se prepararon destinos nuevos para la repetición correcta: no se debilitó la protección de exportación ni se sobrescribieron estudios. wine-picker-rejection.log conserva otro rechazo del candidato: el helper Wine abría antes de confirmar la carga asíncrona de la carpeta y seleccionaba Mi biblioteca dos veces mediante Left. Se verificó el directorio solicitado con xclip antes de abrirlo y se seleccionó explícitamente la primera opción del filtro, de forma idempotente; no se alteró el oráculo de píxeles. El harness Linux comparativo no cambió su secuencia.

Los comandos y dependencias de los harness están en el [catálogo](../../development/SCRIPTS.md). Desde la raíz, para cada binario anterior/final:

```sh
xvfb-run -a -s '-screen 0 1440x1000x24 -nolisten tcp' python3 scripts/bench/bench-navigation.py /ruta/al/visor --runs 3 --output /tmp/navegacion.json
xvfb-run -a -s '-screen 0 1440x1000x24 -nolisten tcp' python3 scripts/bench/bench-library-startup.py /ruta/al/visor /ruta/de/pruebas --runs 3 --studies 0 100 1000 > /tmp/arranque.csv
```
 Conserve el binario anterior y ejecute ambas versiones en serie bajo el mismo display/corpus/medio. El tablero [boards.md](../../../boards.md) separa lo completado de los objetivos globales pendientes. Estas mediciones no sustituyen Windows/macOS nativos, sesiones largas ni pruebas de medios físicos.

Comprobar los registros conservados, desde la raíz:

```sh
(cd docs/evidence/2026-12-02-opt001 && sha256sum -c records-SHA256SUMS.txt)
```
