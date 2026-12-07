# Auditoría de rendimiento del visor · QA-003

Esta auditoría cubre REQ-007,014,017–019,022–024,040 y 042 en el ejecutable Linux amd64 entregado con UI-072. SHA-256 `5bbcf150c99191eb35b7ed0a787ce0bfafa0afee11585601a8af6599dd2bfa18`.

## Entorno

Fedora 45, Pentium Gold G6405 de 2 núcleos y 4 hilos, 15,4 GiB de RAM, NVMe/Btrfs, Go 1.27.4 y Xvfb con Mesa por software. Área cliente de 960 × 640 en el visor y perfil limpio por proceso. Se ejecutaron tandas secuenciales con `GOMAXPROCS=2` y `LP_NUM_THREADS=2` y había carga de fondo del escritorio anfitrión. Todos los estudios fueron sintéticos. Esta tanda cubre software gráfico y el SSD local. La gráfica integrada, HDD, USB y los ejecutables nativos de Windows y macOS quedan fuera de la medición.

## Cuatro vistas durante 100 ciclos

Cuatro radiografías independientes de 3000 × 3000 y 16 bits, verificadas por su marcador central antes y durante los cambios de layout, navegación y selección. Los [registros de memoria](memoria-100-ciclos.csv) muestran 309 MiB de RSS con las cuatro vistas preparadas y 404 MiB tras el ciclo 100 y tres segundos en reposo, un aumento del 31 %. El PSS final fue 361 MiB y el PSS anónimo pasó de 202 a 297 MiB. Un tick en tres segundos equivale aproximadamente al 0,33 % de un núcleo en reposo. El cgroup limitado a 2 GiB alcanzó 387 MiB de pico sin eventos OOM. El RSS excede los 300 MB de REQ-019 desde el inicio de la comparación.

## Perfil complementario de memoria

En otra compilación Linux con las mismas etiquetas de producción, una señal de diagnóstico hizo un perfil de heap y luego ejecutó la recuperación explícita de páginas de Go, con las cuatro imágenes todavía abiertas. La muestra separada de un solo original de 3000 × 3000 registró 271 MiB de RSS antes de montar la comparación. Al terminar sus 20 ciclos, el RSS bajó de 345 a 286 MiB con la recuperación. El heap vivo quedó en 98 MiB tras GC. En el perfil muestreado, `DecodeReader` concentró 68,69 MB de los 94,64 MB atribuidos, consistente con los cuatro originales de alrededor de 18 MB cada uno. Los restantes incluyen fuentes, widgets y otros objetos. [Contadores del runtime](heap-go-20-ciclos.json).

Se recuperaron 59 MiB de RSS en ese ensayo y la diferencia frente al heap vivo siguió siendo importante. El resultado confirma páginas Go recuperables y carga útil de imágenes. La curva de RSS de la corrida de 100 ciclos por sí sola es insuficiente para diagnosticar una fuga y el perfil de Go no atribuye las asignaciones nativas de Fyne/Mesa. La siguiente iteración de memoria puede comparar perfiles de inicio y cierre con el binario de entrega y separar memoria gráfica, páginas ociosas y muestras retenidas antes de cambiar límites o introducir GC explícito.

## Verificación de herramientas

Los benchmarks de arranque y navegación ahora buscan la ventana sintética visible por el PID del proceso. Filtrar por «DICOM Viewer» podía omitir la ventana cuando el primer estudio ya había cambiado su título. La primera corrida de estrés se descartó porque el clic de búsqueda apuntaba a la coordenada anterior del explorador. Se corrigió el punto de prueba y el oráculo volvió a verificar las cuatro identidades. La distribución local y el código de la aplicación corresponden al binario auditado.

## Reposo y navegación 2D

En Bienvenida con perfil vacío, después de estabilizar la ventana de 674 × 462, se midieron 190 MiB de RSS, 148 MiB de PSS y 0,40 % de CPU de un núcleo durante cinco segundos. El objetivo de 80 MB de RSS queda incumplido en este entorno por software. Tanto Bienvenida como la comparación cumplieron el objetivo de CPU en reposo de menos del 1 %.

Se recorrieron 180 transiciones de una serie de 16 cortes de 256 × 256. La tabla usa la mediana de tres ejecuciones por fuente. El máximo es el peor gesto observado. En las 4.215 muestras de la región central sólo se vieron píxeles del corte anterior o del destino. [Resultados por ejecución](navegacion.json).

|Fuente|Primer corte desde lanzamiento, ms|Mediana de rueda, ms|Máximo de rueda, ms|
|---|---:|---:|---:|
|Carpeta|975,4|79,4|212,5|
|ZIP Store|836,0|52,5|98,1|
|ZIP Deflate|818,1|51,7|81,8|

Las tres medianas de rueda superan el objetivo preferido de 50 ms. El primer corte en carpeta se mostró en 866 a 1.562 ms según la corrida, con la caché del sistema en su estado normal. Los tiempos incluyen Fyne, entrega de eventos y observación gráfica en Xvfb. Las diferencias entre formatos en este corpus pequeño no identifican por sí solas un costo de lectura o descompresión.

## Arranque y selección en biblioteca

Tres repeticiones por tamaño y condición de caché. La caché corresponde a los archivos DICOM y se comprobó la residencia de páginas antes de cada ejecución. Con cero estudios, el punto final es Bienvenida pintada. Con biblioteca, es el primer raster del último estudio seleccionado y verificado. Los tiempos incluyen abrir el espacio de trabajo y elegir el estudio en el harness. [Resultados por ejecución](arranque.csv).

|Estudios|Caché de archivos|Mediana, s|Máximo, s|
|---|---|---:|---:|
|0|Vacía|0,33|1,14|
|100|Fría|2,14|2,37|
|100|Caliente|1,68|5,32|
|1.000|Fría|2,70|2,99|
|1.000|Caliente|1,93|1,95|

El primer intento de la matriz terminó por timeout en la tercera corrida de 100 estudios con caché caliente. El segundo intento completó la matriz y esa misma combinación necesitó reintroducir la búsqueda una vez, a los tres segundos. Los 5,32 s incluyen el reintento. El diagnóstico de si se perdió el foco, el filtro o la selección inicial requiere otra prueba de interacción.

## Costo aislado de las iteraciones

Medianas de tres repeticiones. El microbenchmark del explorador preparó 100, 1.000 y 10.000 series, con una instancia sintética por serie, una fecha común y un término que coincide con todos los pacientes. Construyó los modelos una vez y repitió `RebuildModels` con la misma consulta y tarjetas existentes. El driver Fyne de prueba registró cuatro procesadores Go y excluye composición OpenGL. La ruta del motor usó dos procesadores Go. [Muestras en ns/op, B/op y allocs/op](microbenchmarks.csv).

|Operación|Mediana|Memoria asignada por operación|
|---|---:|---:|
|Reconstruir el explorador con los mismos 100 resultados|0,48 ms|0,43 MiB|
|Reconstruir el explorador con los mismos 1.000 resultados|5,79 ms|4,86 MiB|
|Reconstruir el explorador con los mismos 10.000 resultados|102,54 ms|66,43 MiB|
|Armar el árbol de carpetas de 10.000 objetos|10,73 ms|3,06 MiB|
|Probar una consulta sin coincidencias en 10.000 objetos|13,96 ms|2,52 MiB|
|Buscar el próximo corte mediante el índice de 10.000 objetos|0,42 µs|32 bytes|
|Decodificar un original de 3000 × 3000 con caché de archivos caliente|11,28 ms|17,20 MiB|
|Raster monocromo 1920 × 1080|9,45 ms|1,99 MiB|
|Construir volumen MPR 512 × 512 × 64 sobre muestras en memoria|12,26 ms|32,43 MiB|
|Extraer corte coronal / sagital del mismo tamaño|0,016 / 1,024 ms|65.952 bytes cada uno|

La extracción sagital accede a las muestras con zancada en el volumen canónico. La diferencia medida es local al motor MPR y la extracción sagital queda en torno a 1 ms en este corpus.

## Hallazgos de código y orden de revisión

1. **Alta. Repetición al finalizar el escaneo local.** `replaceLibrary` reconstruye el índice, el explorador y el árbol de carpetas mediante `filter`. El cierre del escaneo vuelve a ordenar, invalidar y reconstruir en el mismo callback gráfico incluso cuando conserva el mismo conjunto. Conviene consolidar la publicación local en una sola operación y medir la selección con 1.000 estudios. [Cierre del escaneo](../../../internal/ui/home/shell/desktop_scan.go), [reemplazo de biblioteca](../../../internal/ui/home/shell/desktop_catalog.go).
2. **Alta en catálogos grandes. Trabajo lineal y asignaciones por consulta.** `SeriesItem.Matches` vuelve a formatear fechas, concatenar campos y normalizar texto por instancia. `RebuildModels` crea mapas, recorre las tarjetas, copia instancias y vuelve a ordenar, incluso con resultados iguales. Cada `filter` arma también el árbol de comparación. Una clave de búsqueda reutilizable por versión, un orden clínico compartido y el árbol bajo demanda permiten atacar costos separados. Hay que mantener la búsqueda por cada campo actual y la selección al filtrar. [Búsqueda](../../../internal/ui/home/browser/model.go), [explorador](../../../internal/ui/home/browser/sidebar.go), [árbol](../../../internal/ui/home/library/catalog_tree.go).
3. **Media. La comparación por carpeta recorre el catálogo al navegar.** Busca la posición inicial con un bucle lineal, busca el siguiente elemento y vuelve a recorrer el catálogo para el contador de estado usando operaciones sobre rutas. El índice que da navegación O(1) por serie ya existe. El trabajo de estado también actualiza una etiqueta técnica y otra de estado del antiguo pie que carecen de montaje en el árbol visible. Se puede medir y retirar ese trabajo sin tocar el HUD visible ni el progreso en Bienvenida. [Navegación por carpeta](../../../internal/ui/home/shell/folder_layout.go), [estado](../../../internal/ui/home/shell/desktop_status.go), [publicación del raster](../../../internal/ui/home/shell/render_publish.go).
4. **Media. Prueba inestable de miniatura de Bienvenida.** `TestWelcomePreviewAndDisconnectedOrigin` falló en 4 de 50 repeticiones con metadatos listos y miniatura ausente en el punto de aserción. Espera un marcador de la cola una vez. La publicación de metadatos en el hilo gráfico puede programar un segundo trabajo para la miniatura después de ese marcador. La regresión debe esperar la publicación de píxeles antes de evaluar el resultado. [Prueba](../../../internal/ui/home/shell/home_model_test.go), [dos fases de la miniatura](../../../internal/ui/welcome/previews.go).


## Próximas iteraciones de rendimiento

- Consolidar la publicación de la biblioteca y construir el árbol de comparación cuando se use. Medir cuántas reconstrucciones produce una actualización y repetir el arranque de 1.000 estudios.
- Reutilizar los campos normalizados de búsqueda y limitar los objetos activos del explorador al área visible. Repetir los casos de 1.000 y 10.000 entradas y el oráculo de continuidad durante la rueda.
- Repetir memoria con render por hardware y con cierres de estudio, desde una compilación con diagnóstico puntual. Comparar RSS, heap vivo y páginas recuperables antes de ajustar presupuestos.

## Pruebas de regresión

Pasaron `go test ./...`, `go vet ./...`, la suite con `-tags ci`, el detector de carreras focal de navegación, filmstrip, estado estable, título y exportación, y las 17 pruebas Python. El ensayo aislado de Bienvenida dejó el fallo reproducible indicado arriba. Las correcciones de esta ronda se aplicaron a los scripts de medición y al registro de evidencia. El manifiesto del ejecutable medido coincide con las fuentes de la aplicación y su SHA-256.
