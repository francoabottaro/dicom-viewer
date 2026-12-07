# Mediciones del visor y de la biblioteca

## Comparación con Weasis 4.8.1 · QA-005

Se repitió la comparación del mismo estudio con la aplicación extraída del RPM oficial para Linux x86-64. [Informe y mediciones](../evidence/2026-12-07-qa005/README.md).

## Comparación con Weasis 3.0.4 · QA-004

La comparación usa el mismo estudio CT local en ambos visores y tres arranques por aplicación. El informe registra latencia, memoria residente, condiciones del ensayo y diferencias funcionales. [Informe y mediciones](../evidence/2026-12-07-qa004/README.md).

## Auditoría del ejecutable vigente · QA-003

Con cuatro radiografías sintéticas de 3000 × 3000, Linux amd64/Xvfb pasó de 309 a 404 MiB de RSS en 100 ciclos. Bienvenida en reposo midió 190 MiB. Las medianas gráficas de rueda fueron 52–79 ms y la continuidad pasó 180 transiciones. El microbenchmark de reconstrucción del explorador con 10.000 resultados idénticos midió 103 ms y 66 MiB asignados por operación. [Entorno, datos y hallazgos de código](../evidence/2026-12-07-qa003/README.md).

## Refrescos de Fyne con estado estable · UI-047

Las pruebas de `internal/ui/home/shell/optimization_test.go` usan el driver de pruebas de Fyne con una serie sintética cargada. El contador intercepta tanto `Canvas.Refresh` como las solicitudes directas de repintado mediante `SetDirty`. Una invalidación explícita del raster comprueba que el contador recibe llamadas.

|Operación observada|Llamadas a `Refresh`|Solicitudes a `SetDirty`|
|---|---:|---:|
|Dos llamadas a `status()`, actualización de herramientas, marcas y dibujo 2D con el mismo estado|0|0|
|Publicación MPR 2D con la misma imagen y las mismas referencias|0|0|

Ambos casos conservaron sus rasters. El ensayo mide invalidaciones solicitadas al canvas. No se midieron CPU en reposo, FPS ni RAM.

UI-049 amplía la prueba de navegación continua con 41 eventos de rueda durante una lectura bloqueada. Se observaron cero invalidaciones de los objetos del selector DICOM, el deslizador, los botones de la tira y las superficies de sus miniaturas residentes. El contorno de selección sí se actualizó. Al desbloquear la lectura se publicó el corte destino. La prueba separada en Fedora 45/Xvfb a 960 × 640 confirmó que los píxeles internos de dos miniaturas, el selector y el deslizador coincidían tras un cambio real de corte.

La auditoría de `internal/ui` conserva refrescos en los siguientes puntos:

|Área|Motivo de invalidación|
|---|---|
|Shell, barra, pie y actividad|Cambios en herramientas, texto, zoom, pestañas, composición 2D/MPR, tutorial, idioma o tema. El indicador se inicia y se detiene al cambiar la actividad real.|
|Tooltip y menús|Una nueva descripción, posición, preferencia de consumo o tema puede cambiar la caja flotante. Mostrarla requiere invalidar su capa de contenido porque `Container.Show` por sí solo no lo hace. Los menús refrescan su contenido al abrir un nivel.|
|Explorador y filmstrip|Cambios de selección, filtros, contenido visible, geometría de desplazamiento o miniaturas que terminan de cargar.|
|Viewport 2D y MPR|Publicación o liberación de un raster, texto o geometría distintos en el HUD, foco activo, marcas editadas o referencias que se movieron. Los reinicios de vista y los errores también retiran contenido visible.|
|Bienvenida, biblioteca, selector y componentes compartidos|Cambios de consulta, favoritos, grupos, selección, tema o idioma. Los previews y las exportaciones actualizan sus widgets cuando llega un resultado. Los renderizadores de controles conservan sus refrescos de apariencia al recibir eventos de Fyne.|

## Trabajo repetido y continuidad · OPT-001

Medianas observadas con el mismo corpus, cinco repeticiones del motor y tres por escenario gráfico. [Entorno, registros y límites](../evidence/2026-12-02-opt001/README.md). La búsqueda usa un índice reutilizable; la fila BuildSeries muestra construcción separada. Bytes/op no son RSS.

|Caso|Antes ms/op|Final ms/op|Antes B/op|Final B/op|
|---|---:|---:|---:|---:|
|NextSeries/1000|3.311838|0.000553|4031434|52|
|NextSeries/10000|46.494090|0.000527|56100777|87|
|BuildSeries/10000|40.823194|27.663453|55620978|13959526|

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

Se conservan todas las variaciones, incluidas regresiones: no se afirma mejora uniforme ni de los presupuestos globales. La prueba adicional de continuidad pasó60 transiciones sin píxeles vacíos/intermedios inesperados en la región muestreada.

Los registros históricos se reúnen en el [índice de mediciones](../evidence/benchmarks/README.md); los [ensayos funcionales de MAINT-004](../evidence/2026-12-02-maint004/README.md) se conservan por separado.

MAINT-004 (2026-12-02): los harness están en scripts/bench, comparten límites de tiempo y publicación atómica y rechazan resultados incompletos. Arranque reconoce800×600 y registra geometría; navegación ordena el ZIP sintético. Los ensayos de regresión cortos (una repetición o0/2 estudios) comprueban funcionamiento; no sustituyen las mediciones históricas ni permiten comparar rendimiento con suites concurrentes. Consulte el [catálogo de scripts](SCRIPTS.md).

## Cola de trabajos cancelables (RES-001, REQ-017/019/020/023/050)

30/11/2026, mismo PentiumG6405/15,4GiB/Fedora45, Go1.27.4 y host interactivo. Tres repeticiones de200ms antes/después, ocho miniaturas pendientes y sustitución sucesiva del trabajo visible prioritario. Mediana2088→306,9ns/op,592→96B/op y4→2allocs/op. El array de la cola se reutiliza al anteponer el trabajo; los96bytes restantes corresponden a crear el contexto cancelable. [Datos y comando exacto](../evidence/benchmarks/worker-queue-bench.txt). La primera tanda posterior coincidió potencialmente con compilación/race y se conserva como exploratoria; los tiempos comparados usan la repetición posterior sin esos trabajos. Hay dispersión entre repeticiones. No es una medición de FPS, RSS ni latencia de navegación.

La eliminación anterior desplazaba elementos sin limpiar la última celda del array: podía conservar la closure de un trabajo retirado o ya terminado aunque la longitud visible fuera cero. Ahora se limpia la celda vacante para permitir que el GC libere sus imágenes capturadas. La regresión comprueba referencias, cancelación, orden, sustitución y cierre. No se reduce el presupuesto de imágenes ni se reutilizan superficies publicadas en Fyne.

## Motor de presentación (REQ-054)

30/11/2026, Pentium Gold G6405 a4,10GHz (2núcleos/4hilos),15,4GiB, Fedora45 x86-64, Go1.27.4, GOMAXPROCS=2. Tres corridas por benchmark,150ms por caso, paquetes en serie (`-p1`). Escritorio interactivo con otras aplicaciones; sin otros tests/compilaciones iniciados por esta tarea durante la tanda. Hay dispersión apreciable y no se presenta como hardware aislado ni garantía de latencia. Fuentes sintéticas12bits en palabras16; muestras y buffers en RAM. [Datos completos](../evidence/benchmarks/display-go-bench.txt).

| Render (mediana) | Gris | RGBA pseudocolor | Gris con buffer propio reutilizado |
|---|---:|---:|---:|
|512²|0,773ms|1,648ms|0,691ms|
|1024²|3,023ms|4,955ms|2,934ms|
|2048²|12,834ms|21,516ms|13,145ms|
|4096²|49,805ms|82,688ms|49,024ms|

Gris asigna tamaño²+8256bytes/3allocs por operación; RGBA cuatro veces los píxeles+8256/3allocs. La API reutilizable reduce a8192bytes/1alloc para el workspace geométrico, con cero asignaciones por píxel. Incluye limpiar el buffer anterior. No mejoró consistentemente todos los tamaños: se conserva la inmutabilidad de las superficies publicadas en Fyne y no se introduce un pool que pueda modificar una textura aún leída por el driver.

Construir tabla8bits:7,8µs/256B/1alloc. Tabla12/16bits en palabras16:1,556/1,470ms,65536B/1alloc. Lookup de caché:2,5µs/320B/22allocs. Actualizar WW/WC forzando ventanas nuevas y construyendo sus tablas:2,012ms mediana/66.020B/25allocs, con LRU limitada. El hash de parámetros pertenece a esta operación, no al bucle de píxeles.

También se midió aplicación de tablas1/3/4bytes con buffers preasignados y bucles de stride fijo, sin asignaciones por operación. Se sustituyó la primera sonda de stride variable para no confundir el coste de un bucle genérico con el formato. RGB empaquetado reduce bytes, pero no produce una imagen RGBA directamente utilizable por Fyne; requeriría otra expansión o una implementación Image con coste de acceso adicional. Se mantiene gris por defecto y RGBA directo sólo para color. Las tablas originales de esta prueba y sus bucles están en `internal/domain/viewport/display_bench_test.go`; no se afirma que estos formatos tengan la misma ruta de subida a GPU.

| Aplicación de tabla, mediana | uint8 | RGB3bytes | RGBA4bytes |
|---|---:|---:|---:|
|512²|0,640ms|0,993ms|0,910ms|
|1024²|3,353ms|4,008ms|3,397ms|
|2048²|10,860ms|17,057ms|23,020ms|
|4096²|57,887ms|69,594ms|57,947ms|

Una vista1024² mediana8,817ms y cuatro18,971ms en esa sonda, con dispersión entre repeticiones; son renders secuenciales y no permiten inferir escalado lineal. Navegar ocho frames512² ya decodificados con tabla compartida:1,170ms por imagen,271.105B/25allocs; excluye E/S, ZIP y despacho/render gráfico. Las primeras tres cifras de la tabla principal y estos escenarios tienen loops y duraciones distintos: no se mezclan para anunciar FPS.

Recursos de procesos aislados: doce ejecuciones del binario de tests Go, cinco iteraciones medidas por proceso, tres por escenario. RSS máximo mediano gris4096²:100,92MiB; RGBA4096²:229,10MiB; cuatro1024²:15,11MiB; navegación512²:15,11MiB. CPU total mediana del proceso0,264/0,423/0,062/0,012s respectivamente. Incluyen arranque/síntesis/GC del ejecutable de benchmark; **excluyen Fyne, GPU y el visor de escritorio**. No son memoria por buffer ni comparaciones de sesiones de usuario. [RSS/CPU/tiempo y comandos](../evidence/benchmarks/display-resources.json).

Reproducir sin pruebas concurrentes:

```sh
GOMAXPROCS=2 go test -p 1 ./internal/domain/imaging ./internal/domain/viewport -run '^$' -bench '^BenchmarkDisplay' -benchmem -benchtime=150ms -count=3
go test -c -o /tmp/display.test ./internal/domain/viewport
python3 scripts/bench/bench-display-resources.py /tmp/display.test --output /tmp/display-resources.json
```

No se vuelven a declarar cumplidos los objetivos globales de80MB en vacío,50ms de UI, equipos físicos2GB/HDD/USB ni plataformas nativas pendientes. [Diseño y compromisos](../user/DISPLAY.md).

## Refinamiento de fuentes (REQ-046)

30 de noviembre de2026. Pentium Gold G6405,2 núcleos/4 hilos,15,4GiB RAM, Fedora45 x86-64, NVMe/Btrfs. Go1.27.4, GOMAXPROCS=2; entradas, cachés y salidas de prueba en `/var/tmp` sobre ese NVMe. Cuatro originales sintéticos3000×3000,16bits,72.003.240bytes en conjunto, generados por `stress-fixtures.py`. ZIP Store y Deflate nivel1. Dependencias sólo de laboratorio: Python3.15, pydicom3.0.2, NumPy2.5.5 y python-xlib0.33. Se descartó una primera tanda que coincidió con compilación/fuzz/race; las siguientes12 ejecuciones se hicieron secuencialmente, sin esas pruebas concurrentes, con caché de SO caliente y sin forzar disco frío.

Cada escenario se ejecutó en un proceso nuevo. Medianas de tres corridas; navegación es la mediana de12 decodificaciones por corrida. **Son tiempos del motor hasta píxeles decodificados, sin Fyne/OpenGL ni presentación en pantalla.** RSS es el máximo observado por `wait4` en ese proceso durante todas sus fases; la columna muestra la mediana de esos máximos. [Datos completos](../evidence/benchmarks/source-strategies.json).

| ZIP / estrategia | Primera imagen decodificada | Índice sin decode | Navegación/decode | Temporal al primer frame | Pico temporal de acceso |
|---|---:|---:|---:|---:|---:|
| Store bajo demanda, acceso directo |15,18ms|1,03ms|12,72ms|0|0|
| Store, extracción completa previa |38,09ms|0,65ms|6,30ms|68,67MiB|68,67MiB|
| Deflate bajo demanda, miembro temporal |25,09ms|0,62ms|12,18ms|17,17MiB|68,67MiB|
| Deflate, extracción completa previa |54,91ms|0,76ms|8,08ms|68,67MiB|68,67MiB|

La primera imagen incluye la extracción previa cuando corresponde. El índice puro excluye ese trabajo y la decodificación realizada dentro del callback progresivo. El temporal mide caché/extraídos para acceso, no las copias finales de importación/exportación. Tras visitar las cuatro imágenes, la caché Deflate retiene los cuatro miembros porque caben en128MiB; no se afirma que el pico de disco permanezca en un solo miembro.

| ZIP / estrategia | Importación verificada | Exportación Store verificada | CPU usuario+sistema | Pico RSS del motor |
|---|---:|---:|---:|---:|
| Store bajo demanda |818,97ms|831,76ms|1,77s|66,80MiB|
| Store extraído |979,68ms|979,88ms|1,84s|66,45MiB|
| Deflate bajo demanda |81,60ms|986,10ms|1,14s|84,32MiB|
| Deflate extraído |1011,08ms|942,42ms|1,91s|67,27MiB|

Importar bajo demanda conserva el ZIP completo; importar la extracción copia sus cuatro objetos. Son representaciones de destino diferentes, por lo que esos tiempos no aíslan únicamente el algoritmo de acceso. Exportar conserva originales descomprimidos byte a byte en ZIP Store y verifica hashes/CRC. CPU comprende todas las fases de cada proceso, no es CPU en reposo ni un porcentaje del programa gráfico.

Estos datos justifican empezar sin extraer el archivo completo y reservar temporales selectivos para Deflate. La navegación desde una extracción ya terminada fue más rápida en este corpus. También hubo un pico RSS mayor en Deflate bajo demanda; no se presenta una mejora universal de velocidad o RAM. Faltan otros corpus/medios y más repeticiones para una comparación estadística. El benchmark Go separa además reconstrucción temporal por lectura y reutilización del miembro.

En `BenchmarkSourceDecode`, sobre el primer original de18MB del ZIP Deflate, la mediana de tres corridas fue40,72ms/op sin reutilización temporal y11,14ms/op con reutilización. Asignaciones acumuladas por decode: aproximadamente18,28MB y18,12MB; conservar el archivo evita reinflarlo, pero cada decode sigue creando las muestras originales. El benchmark no equivale a la LRU de imágenes ni a un frame gráfico. Se ejecutaron además los benchmarks de escaneo0/100/1000, ZIP y transferencia; [salida completa con ns/op/B/op/allocs/op](../evidence/benchmarks/source-go-bench.txt). Los tests pequeños de transferencia usan las muestras NATIVE8/NATIVE16; las cifras de72MB están separadas en la tabla anterior.

Reproducción:

```sh
python scripts/fixtures/stress-fixtures.py /var/tmp/fantomas-nuevos
# Crear ZIP Store y Deflate nivel1 con los cuatro originales y nombres DICOM/IM…
go test -c -o /var/tmp/source-metrics.test ./internal/infra/transfer
python scripts/bench/bench-sources.py /var/tmp/source-metrics.test /ruta/store.zip /ruta/deflate.zip \
  --scratch-parent /var/tmp --runs 3 --output /var/tmp/mediciones.json
GOMAXPROCS=2 DICOM_BENCH_ZIP=/ruta/deflate.zip go test ./internal/infra/transfer \
  -run '^$' -bench BenchmarkSourceDecode -benchmem -count=3
```

El script mide únicamente entradas sintéticas/anonimizadas de laboratorio y necesita el ejecutable de pruebas, no distribuye herramientas adicionales al usuario final. Las cifras del proceso gráfico y las limitaciones previas siguen separadas a continuación.

La medición gráfica descubrió dos costes adicionales del lateral. Generar1000 etiquetas de pacientes con nombre/origen repetido tardó3.797.451.737ns, acumuló581.972.432B y10.809.879 asignaciones en una operación. Cachear el texto compacto y continuar sus sufijos redujo la mediana de tres operaciones a5.987.348ns,7.288.184B y25.057 asignaciones. [Salida del benchmark antes/después](../evidence/benchmarks/source-selector-bench.txt). Se trata de una operación del selector, no del tiempo completo del programa; cada muestra ejecuta una vez1000 nombres sobre el mismo equipo.

El lateral conserva su VScroll/VBox y su diseño. Las filas fuera del área visible ahora usan celdas ligeras para evitar crear todos los renderers de tarjetas al indexar. La prueba de interfaz comprueba1000 identidades, pocos renderers iniciales y acceso/selección de la última tarjeta al desplazar. Se repitió el arranque gráfico para medir el efecto conjunto, sin extrapolar estas cifras aisladas al proceso completo.

Arranque gráfico final sobre el mismo NVMe, Xvfb/Mesa software, ventana960×640 y bienvenida780×440. Tres observaciones por escenario. `cold` exige cero páginas DICOM residentes antes del arranque; no significa SO reiniciado/disco físico frío. `warm` contrasta el número esperado de páginas con fincore. [CSV completo](../evidence/benchmarks/source-startup.csv).

| Biblioteca / páginas | Ventana visible | Último estudio seleccionado y verificado | RSS en ese momento | Máximo RSS, mediana |
|---|---:|---:|---:|---:|
| Vacía, bienvenida |179,9ms|—|169,58MiB|169,58MiB|
|100 estudios, cold |175,7ms|2689,3ms|208,06MiB|208,06MiB|
|100 estudios, warm |175,7ms|2670,7ms|200,30MiB|201,23MiB|
|1000 estudios, cold |301,2ms|3837,9ms|214,75MiB|214,75MiB|
|1000 estudios, warm |219,5ms|3386,2ms|214,80MiB|218,91MiB|

El tiempo de selección incluye la bienvenida, el selector de carpeta vacía, cambio real a Mi biblioteca, escritura del filtro y clic de tarjeta. Hay esperas deliberadas de automatización, de modo que no es tiempo puro de indexación ni apertura automática de imagen. Se verifica NATIVE8 con sus ocho grises y UID de fixture distintos, como en la prueba de portabilidad. El harness ahora exige simultáneamente nombre y PID (`xdotool --all`) y busca la bienvenida centrada; evita abrir el popup masivo usando el teclado del selector. Las corridas anteriores que eligieron otra fuente/ventana o agotaron el plazo se descartaron.

La tanda anterior a materializar sólo filas visibles llegó a aproximadamente1GiB en1000 estudios y no completó todas las selecciones. Es una observación de diagnóstico, no una comparación estadística pareada. La tabla final muestra el comportamiento efectivamente repetido. El RSS en vacío continúa por encima del objetivo de80MB y no se declara cumplido. El equipo físico de2GB, HDD/USB y drivers nativos de otros SO siguen pendientes.

Navegación gráfica real: otra serie artificial de16 imágenes uniformes256², con salida esperada distinta por corte y ventana LINEAR C128/W256. Se midieron veinte movimientos de rueda por proceso, diez de avance y diez de regreso, esperando los píxeles centrales correctos. Tres procesos por tipo de fuente, en el mismo Xvfb/Mesa software. Se usa mousedown/mouseup para evitar el retardo artificial de100ms de `xdotool click`. Las latencias incluyen inyección del evento, cola de UI, render y sondeo X11, sin afirmar FPS de pantalla física. [Resultados completos](../evidence/benchmarks/source-navigation.json).

| Fuente | Primera imagen visible, mediana | Rueda hasta píxeles correctos, mediana | Mediana de máximos por corrida | CPU en reposo, un núcleo | RSS final mediano |
|---|---:|---:|---:|---:|---:|
| Carpeta nativa |1080,77ms|83,11ms|179,66ms|0,67%|217,22MiB|
| ZIP Store |1016,70ms|82,08ms|229,75ms|0,33%|214,44MiB|
| ZIP Deflate |851,36ms|82,37ms|179,73ms|0,67%|214,31MiB|

CPU en reposo se obtiene de ticks de `/proc` durante tres segundos después de completar la carga. RSS final incluye las veinte navegaciones; el máximo observado de cada proceso está en el JSON. La latencia gráfica en este entorno supera el objetivo preferente de50ms aunque el motor decodifique mucho antes. No se oculta esa diferencia ni se atribuye a almacenamiento una mejora de UI no demostrada. Para reproducir: `DISPLAY=:pantalla_privada python scripts/bench/bench-navigation.py /ruta/visor --scratch-parent /var/tmp --runs 3 --output /var/tmp/navegacion.json`. El script crea y elimina exclusivamente su corpus sintético y las copias del ejecutable.

28 de noviembre de 2026. Intel Pentium Gold G6405 a 4,10 GHz, 2 núcleos y 4 hilos, unos 15,4 GiB de RAM, disco NVMe. Host Fedora 45. Benchmarks con Go 1.27.4 linux/amd64 en Debian bookworm, datos sintéticos y caché de archivos caliente. El equipo físico de 2 GB, HDD y USB siguen pendientes.

## Proceso gráfico

Se arrancó un proceso nuevo por escenario con Xvfb X11 a 1024 × 768, ventana de 960 × 640, Mesa por software. El tiempo hasta ventana visible se midió con xdotool. Tras el render se leyó /proc/PID/status y smaps_rollup. CPU se obtuvo como diferencia de jiffies sobre tres segundos, a 100 Hz. Cifras de una observación por escenario.

| Escenario | Ventana visible | RSS del proceso | PSS | CPU en reposo |
|---|---:|---:|---:|---:|
| Biblioteca vacía | 1046 ms | 170,9 MiB | 130,4 MiB | 0,67 % |
| Una imagen 3000 × 3000 de 16 bits | 514 ms | 214,8 MiB | 174,1 MiB | 0,33 % |
| Cuatro originales 3000 × 3000 simultáneos | 509 ms | 250,8 MiB | 210,3 MiB | 0,67 % |

La ventana mínima de Fyne de la fase 0 ya alcanzó 150.528 KiB de RSS bajo Xvfb. El proceso supera los objetivos de RAM en vacío y con una imagen en este entorno. La caché LRU de 32 MiB (8 MiB en bajo consumo) limita sus referencias a originales. Cada visor activo conserva el original que muestra y su propia superficie de pantalla. El heap de Go está disponible en Archivo → Recursos. La memoria residente también incluye Fyne, bibliotecas, fuentes y renderizado OpenGL. La latencia extremo a extremo en una pantalla física sigue pendiente. La medición de memoria gráfica con el controlador Intel figura más abajo.

La repetición tras reutilizar la disposición del HUD y suprimir las animaciones de Fyne incluye perfiles de heap, corridas de 100 ciclos con cuatro originales y mediciones de reposo con aceleración Intel. [Resultados de TASK-013](../evidence/2026-12-03-resources/README.md).

Después, el explorador pasó a refrescar sólo los elementos modificados de las tarjetas. En el microbenchmark de búsqueda, las asignaciones bajaron de 4.713.946 a 962.014 bytes por operación. Esta medición corresponde al driver de prueba. [Benchmark y RSS del visor](../evidence/2026-12-03-series-search/README.md).

El perfil de seguimiento distinguió el heap vivo de las páginas libres que aún ocupaban RSS. El ensayo de 100 ciclos con el límite flexible de Go en 128 MiB terminó en 311.216 KiB de RSS con cuatro originales. También se midieron la construcción y extracción de planos MPR antes y después de copiar por filas y se verificó el búfer reutilizable de la escritura de derivados. [Perfil y pruebas de MPR](../evidence/2026-12-03-mpr-memory/README.md).

Los datos de la escena pueden regenerarse con `python3 scripts/fixtures/stress-fixtures.py /ruta/a/una/carpeta-nueva`. Se abrió la carpeta por argumento, se pulsó 4 y se seleccionó una instancia distinta por cuadrante. Captura de los cuatro patrones sintéticos (captura histórica retirada).

## Benchmarks Go de referencia

Ejecutar `DICOM_VIEWER_BINARY="$PWD/dist/linux-amd64/dicom-viewer" go test -bench=. -benchmem ./...`. Las asignaciones representan bytes acumulados por operación. En la medición histórica de escaneo se variaba el identificador de estudio, pero se repetían los de serie e instancia. El benchmark actual verifica la unicidad de los tres identificadores antes de iniciar el cronómetro. El benchmark de paquete incluye el binario y dos originales. Las exportaciones incluyen verificación por relectura.

| Operación | ns/op | B/op | allocs/op |
|---|---:|---:|---:|
| Abrir directorio central ZIP | 6.878 | 6.424 | 35 |
| Acceso a caché | 12,04 | 0 | 0 |
| Leer cabecera DICOM sintética | 52.601 | 22.340 | 574 |
| Decodificar DICOM sintético de 4 × 2 | 104.681 | 22.740 | 576 |
| Escanear biblioteca vacía | 18.463 | 1.299 | 26 |
| Escanear 100 archivos, fixture histórico | 13.005.703 | 2.551.059 | 50.960 |
| Escanear 1000 archivos, fixture histórico | 148.058.849 | 26.007.909 | 509.302 |
| Generar tabla de ventana/nivel | 1.004.524 | 65.536 | 1 |
| Transformar superficie | 12.742.581 | 614.464 | 2 |
| Miniatura | 32.322 | 2.368 | 2 |
| Importar carpeta | 4.352.548 | 128.209 | 1243 |
| Exportar ZIP almacenado | 1.701.828 | 136.290 | 1243 |
| Exportar ZIP rápido | 2.107.640 | 1.779.201 | 1273 |
| Exportar ZIP normal | 2.353.704 | 2.305.360 | 1274 |
| Crear paquete portable Linux | 511.949.873 | 473.216 | 1629 |

Se eligió almacenar sin compresión por defecto tras medir los tres modos. Para estos tamaños el escaneo permite comenzar sin índice persistente. Los resultados pueden variar con la compresibilidad y la latencia del medio. `make profile` genera perfiles CPU y heap de la transformación para `go tool pprof`. Quedan pendientes las sesiones de horas y los tiempos en HDD y USB físicos. Las mediciones de la GPU Intel y de selección desde el NVMe se detallan más abajo.

## Comprobaciones adicionales

El benchmark opcional `BenchmarkDecodeRadiograph` leyó y decodificó un original nativo sintético de 18 MB en **20,8 ms/op**, con 18.030.145 B/op y 596 asignaciones. La ruta de esta ejecución estaba en tmpfs. El valor describe decodificación y lectura en memoria, con la orientación y calibración habituales del fixture. Para repetirlo, indicar su ruta en DICOM_TEST_LARGE_IMAGE.

Se comparó la presentación de una superficie ya calculada de 960 × 640 en el pintor de pruebas Fyne. canvas.Image tardó 85,8 ms/op, canvas.Raster 83,8 ms/op y el widget de visor que añade fondo, borde y superposición 131,2 ms/op. La captura software del canvas forma parte del tiempo. Se conserva canvas.Image para recibir el fotograma preparado fuera del hilo gráfico. Esta comparación no mide el intercambio de buffers del controlador OpenGL.

Una repetición de la medición estática con cuatro imágenes dio 248,6 MiB de RSS, 208,3 MiB de PSS y 0,67 % de CPU en reposo. La captura enlazada muestra el número de instancia en cada visor.

## Renderizado interactivo

Se comparó la transformación geométrica antes y después de calcular las coordenadas de origen por bandas para cada rotación ortogonal. La prueba conserva el muestreo de la imagen original y contrasta cada píxel de la superficie con la transformación inversa de referencia, incluso con escalado, inversión de ejes y bandas incompletas. Las cifras son medianas de tres corridas con GOMAXPROCS=2 en el Pentium descrito, concurrentes con un ensayo gráfico.

| Superficie | Antes | Después | Asignaciones/op finales |
|---|---:|---:|---:|
| Miniatura | 33,5 µs | 16,8 µs | 2 |
| 960 × 640 | 8,72 ms | 4,10 ms | 2 |
| 1920 × 1080 | 30,78 ms | 11,06 ms | 2 |
| 3840 × 2160 | 98,16 ms | 39,95 ms | 2 |

Estas cifras miden la producción de una superficie monocroma en Go. El tiempo entre el gesto y la presentación en pantalla también incluye despacho, composición, transferencia gráfica y refresco del monitor.

## Sesión de cuatro visores con recursos limitados

Se ejecutó el escritorio en Debian 12 con Xvfb, Mesa por software, dos CPU de cuota y límite de memoria de 2 GiB sin swap adicional. La carpeta de entrada contenía cuatro originales sintéticos independientes de 18 MB. Cada ciclo cambió el layout, navegó y volvió a seleccionar una instancia en cada visor. El límite restringe el contenedor sobre el mismo host de 15,4 GiB. El ensayo en un equipo físico de 2 GB sigue pendiente.

En una primera corrida con el modo normal, 100 ciclos necesitaron 257 s de interacción. Tres segundos después el RSS era 261,8 MiB y el PSS 238,4 MiB. El máximo RSS fue 303,7 MiB. Durante tres segundos de reposo se registraron dos ticks de CPU a 100 Hz (0,67 % de un núcleo). El grupo de control registró 236,7 MiB de pico y cero eventos OOM. El RSS del proceso incluye páginas compartidas y su contabilización difiere de la del grupo. Durante esta primera corrida, la espera del doble clic de Fyne podía dirigir una selección rápida al visor anterior. El número de imágenes simultáneas de esa corrida quedó sin confirmar.

Para repetir el ensayo, genere los cuatro originales con `scripts/fixtures/stress-fixtures.py` y ejecute el siguiente comando en un display privado con xdotool y Xvfb. El script lee RSS y PSS de /proc y los contadores del grupo vigente. El entorno de pruebas puede montar la aplicación y los originales en sólo lectura.

```sh
xvfb-run -a -s '-screen 0 1024x768x24' bash scripts/qa/stress-gui.sh "$PWD/dist/linux-amd64/dicom-viewer" /ruta/a/fantomas
```

La corrida de bajo consumo con la corrección de selección de visor mostró los originales #1, #2, #3 y #4 al iniciar y al terminar los 100 ciclos. Duró 256 s de interacción. El RSS inicial fue 251,0 MiB, el máximo 364,3 MiB y el final 335,0 MiB. El PSS final de 313,0 MiB se distribuyó en 237,8 MiB de mapeos anónimos, 44,7 MiB en bibliotecas gráficas, 24,4 MiB en el ejecutable y 6,1 MiB en otros mapeos. El grupo alcanzó 308,4 MiB, sin eventos OOM. Se observó un tick de CPU en tres segundos de reposo (0,33 % de un núcleo). El pico y el RSS final superan la meta de 300 MB con cuatro imágenes. La LRU de bajo consumo limita las imágenes inactivas. Los cuatro originales abiertos y el escritorio requieren memoria adicional. [Muestras de RSS y PSS al inicio, cada diez ciclos y al terminar](../evidence/benchmarks/consumo-100-ciclos.csv).

## Gráfica integrada Intel

Se ejecutó el mismo binario Linux amd64 en Fedora 45 bajo un compositor KWin virtual privado y XWayland. glxinfo confirmó aceleración con Mesa Intel UHD Graphics 610 y el proceso abrió el controlador i915. Se usó el hardware gráfico del Pentium sin ocupar un monitor físico. Cada escenario arrancó en un proceso independiente, con ajustes predeterminados.

| Escenario | Ventana visible | RSS en reposo | PSS | CPU en reposo |
|---|---:|---:|---:|---:|
| Vacío | 2203 ms | 130,6 MiB | 91,1 MiB | 0,67 % |
| Una radiografía de 3000 × 3000 | 1075 ms | 139,2 MiB | 100,3 MiB | 0,67 % |
| Cuatro originales tras tres ciclos de interacción | Sin cronómetro de inicio | 272,4 MiB | 233,3 MiB | 0,67 % |

Con cuatro originales el proceso tenía 216,0 MiB de RSS al completar la primera selección. Al finalizar se verificó en la captura el número de instancia de cada visor. El contador DRM i915 de ese cliente informó 26,4 MiB residentes en memoria del sistema, incluidos buffers compartidos. Esa cifra y el RSS pueden describir páginas superpuestas. La unidad de los presupuestos del producto es el MB decimal. En este ensayo el escenario de una imagen y el de cuatro cumplieron el objetivo de memoria. La biblioteca vacía superó 80 MB y su ventana tardó más de los dos segundos objetivo. El tiempo de inicio comprende la creación de la ventana en XWayland. Captura de los cuatro originales sobre Intel UHD 610 (captura histórica retirada).

## Transferencia de cuatro radiografías

Se midieron cuatro estudios sintéticos de 3000 × 3000 y 72.003.240 bytes en total, con entrada y salida en tmpfs, Go linux/amd64 y GOMAXPROCS=2. Cada fila usa un proceso de pruebas independiente y tres operaciones. El RSS máximo corresponde a todo ese proceso, incluido el adaptador. Los tiempos de CPU incluyen las tres operaciones, inicialización y limpieza del proceso. El rendimiento en MB/s cuenta bytes DICOM seleccionados, incluido el caso de paquete que además copia el visor.

| Operación | Media por operación | MB/s | Pico RSS | CPU usuario + sistema, 3 operaciones |
|---|---:|---:|---:|---:|
| ZIP sin compresión | 903 ms | 79,74 | 15,6 MiB | 2,65 s |
| ZIP rápida | 939 ms | 76,69 | 19,7 MiB | 2,72 s |
| ZIP normal | 1168 ms | 61,66 | 21,2 MiB | 3,29 s |
| Importar carpeta | 986 ms | 73,03 | 15,5 MiB | 2,77 s |
| Crear paquete con visor Linux | 1402 ms | 51,35 | 16,7 MiB | 4,03 s |

Para repetir con una carpeta sintética en el medio de interés, indique su ruta en `DICOM_BENCH_STUDIES`, la carpeta temporal de destino en `TMPDIR` y el ejecutable en `DICOM_VIEWER_BINARY`. Ejecute `go test -run '^$' -bench 'Benchmark(ExportZIP|ImportFolder|Package)$' -benchtime=3x -benchmem ./internal/infra/transfer`. El ejercicio verifica el contenido por relectura. Un HDD, una memoria USB y una radiografía con diferente compresibilidad pueden dar otras cifras.

## Lectura de metadatos desde un archivo

El ensayo del 29 de noviembre usó Go 1.27.4 linux/amd64 en Fedora 45, GOMAXPROCS=2 y archivos locales con páginas calientes. Se alternaron cinco ejecuciones de 60 inspecciones por fixture para cada método. La tabla muestra medianas. El control reproduce el recorrido previo con el mismo límite de 4 MiB. Los bytes y las llamadas de lectura se cuentan en el descriptor de archivo. Los bytes asignados se acumulan durante una operación.

| Archivo | Lecturas antes → actual | Bytes leídos antes → actual | Tiempo antes → actual | Bytes asignados antes → actual |
|---|---:|---:|---:|---:|
| NATIVE16 de 4 × 2 | 110 → 3 | 1.380 → 1.118 | 84,1 → 42,4 µs | 22.295 → 23.191 |
| Cabecera corta con secuencia de longitud indefinida | 115 → 3 | 10.018 → 4.420 | 96,2 → 44,7 µs | 33.296 → 32.009 |
| Cabecera larga, comienzo de píxeles en el byte 9.086 | 119 → 120 | 18.272 → 22.368 | 89,8 → 127,6 µs | 42.784 → 61.832 |
| Radiografía CR pública de 1760 × 2140 | 230 → 3 | 16.773.348 → 4.448 | 6.442,2 → 94,5 µs | 16.825.577 → 61.641 |

La CR tiene cuatro secuencias de longitud indefinida antes de Pixel Data. La primera ventana evita que la búsqueda de sus delimitadores relea datos de imagen. La cabecera larga necesita una segunda inspección y paga el coste de los 4096 bytes iniciales. La prueba independiente compara todas las muestras de la CR con pydicom y NumPy. [Verificación de fidelidad](TESTING.md#cabeceras-y-comparación-independiente-de-píxeles).

Para repetir ambas rutas, prepare `DICOM_PUBLIC_CR` como se indica en la guía de pruebas y ejecute el siguiente comando.

```sh
GOMAXPROCS=2 go test -run '^$' -bench '^BenchmarkFileMetadata(FullParse)?$' \
  -benchtime=60x -count=5 -benchmem ./internal/domain/dicom
```

## Inicio desde una biblioteca en NVMe

Las cifras de esta sección corresponden a la revisión previa a la bienvenida flotante. El script actual mide la bienvenida cuando la biblioteca está vacía. Con estudios, abre una carpeta sintética desde la bienvenida y luego selecciona el estudio desde Mi biblioteca. Esta secuencia difiere del ensayo histórico.

El ensayo del 29 de noviembre de 2026 utiliza el ejecutable gráfico en Fedora 45 sobre el Pentium G6405, con X11 en Xvfb de 1024 × 768, cliente de 960 × 640, escala 1 y Mesa por software. Cada proceso arranca sin argumentos desde otro directorio. El ensayo prepara bibliotecas de 0, 100 y 1000 estudios en Btrfs sobre NVMe con compresión zstd de nivel 1. Cada estudio lleva UID propios y una instancia sin extensión. Las imágenes de carga contienen muestras sintéticas de 12 bits en una matriz de 256 × 256. La última es el fantoma conocido de 4 × 2, con una cabecera de más de 8 KiB.

Para el caso frío se sincronizan los archivos, se solicita la expulsión de sus páginas con `POSIX_FADV_DONTNEED` y se verifica que queden cero páginas DICOM residentes con `fincore`. En el caso caliente todas las páginas deben estar residentes antes de arrancar. El ejecutable, las bibliotecas del sistema, los metadatos del directorio y la caché interna del dispositivo pueden estar calientes. En ambos casos el usuario de prueba busca por el identificador del último estudio y lo selecciona en Mi biblioteca. Los tiempos parten del lanzamiento e incluyen el procesamiento de entrada y el muestreo de la pantalla. Se comprueban los tres canales de los ocho grises en la captura. El RSS es una lectura puntual del proceso y el máximo proviene de VmHWM.

Para repetir en un escritorio de pruebas Linux con Xvfb, xauth, xdotool, ImageMagick y fincore, instale pydicom 3.0.1 y python-xlib 0.33 en un entorno Python de desarrollo. Indique un directorio existente del dispositivo elegido para los archivos temporales. El script utiliza subdirectorios propios y los retira al terminar.

```sh
xvfb-run -a -s '-screen 0 1024x768x24' python3 scripts/bench/bench-library-startup.py \
  dist/linux-amd64/dicom-viewer /ruta/al/directorio/de/pruebas --runs 5 > arranque.csv
```

La opción `--compare /ruta/al/binario/anterior` alterna ambos ejecutables sobre los mismos archivos y restablece la condición de caché antes de cada proceso. Los ejecutables Linux amd64 de la serie se identifican por SHA-256, `cf264a958d899f70afa76d835eed9f9a79def8d2e3e85d38c7fd17f782fed483` (anterior) y `0bd649dd783f1983a2c7fb04ccf7c50ed0d4485c72afea294e0b4edc18a71d3d` (actual). La columna `io_read_bytes` corresponde al proceso completo según el kernel. `pages_after` cuenta páginas del sistema de archivos una vez cerrado el visor. Estas cifras incluyen efectos de lectura anticipada y compresión del sistema de archivos.

Cinco procesos por ejecutable y condición, con orden alternado, dieron las siguientes medianas. El tiempo de selección termina cuando el último estudio está visible con sus ocho muestras correctas. El RSS se toma al pintar el menú en vacío o al confirmar la imagen en pantalla. [Las 50 ejecuciones individuales](../evidence/benchmarks/arranque-biblioteca-nvme.csv).

| Estudios | Caché de datos | Menú pintado actual (ms) | Estudio visible antes (ms) | Estudio visible actual (ms) | RSS actual (MiB) |
|---:|---|---:|---:|---:|---:|
| 0 | vacía | 204,2 | — | — | 167,3 |
| 100 | fría | 228,8 | 735,6 | 759,8 | 181,8 |
| 100 | caliente | 200,4 | 697,0 | 736,9 | 182,3 |
| 1000 | fría | 216,1 | 1.227,7 | 1.138,6 | 187,8 |
| 1000 | caliente | 213,5 | 791,5 | 774,6 | 189,0 |

Con 1000 estudios y sus páginas expulsadas, la mediana hasta ver la imagen bajó 89,1 ms. Con 100 estudios subió 24,2 ms en frío y 39,9 ms en caliente. La dispersión del escritorio y los reintentos de selección cada 350 ms limitan la interpretación de esas diferencias. Estos archivos de carga tienen cabeceras simples. El coste de las secuencias de longitud indefinida se midió aparte sobre la CR pública. La biblioteca vacía sigue por encima del objetivo de 80 MB de RSS.
