# Perfil de memoria del visor y copias por fila en MPR

## Memoria con cuatro originales · TASK-013 y REQ-017, 019

En Fedora 45 amd64 con Pentium G6405, Xvfb y un cgroup de 2 GiB, se repitió el perfil de la compilación con la búsqueda optimizada. Los cuatro originales sintéticos de 3000 × 3000 y 16 bits ocuparon unos 69 MiB en el heap. El heap vivo medido tras GC pasó de 100.893.720 bytes al inicio a 106.790.616 bytes al ciclo 40. En ese último ciclo, el RSS pasó de 392.800 a 308.148 KiB tras devolver páginas al sistema con `debug.FreeOSMemory`. Esta operación se usó en una compilación de diagnóstico. [Muestras de heap](heap-samples.txt)

En otra ejecución, el mismo visor sin instrumentación completó 100 ciclos con `GOMEMLIMIT=128MiB` y los cuatro grises verificados. Terminó con 311.216 KiB de RSS, 267.697 KiB de PSS y cero OOM. La muestra de reposo marcó tres ticks a 100 Hz en tres segundos. El RSS final de la prueba anterior sin ese ajuste fue de 428.080 KiB. La comparación entre las dos corridas orienta la investigación y sus tiempos incluyen tareas concurrentes. El RSS con el límite todavía supera 300 MB. El límite del runtime de Go cubre sus propias asignaciones y permite excedentes. La aplicación conserva la política del entorno para admitir cargas como dos volúmenes de MPR y originales de distintos tamaños. [Registro de 100 ciclos](stress-gomemlimit-100.txt) · [Corrida anterior](../2026-12-03-series-search/README.md)

## Copias de vóxeles · REQ-013, 023, 042

`internal/mpr/volume.go` calcula los pasos de los ejes en bytes una vez. La reconstrucción copia filas contiguas en bloque y recorre los vóxeles por paso cuando la orientación requiere acceso separado. Se respetan el orden de los cortes, las inversiones de ejes y las comprobaciones de cancelación entre filas. Las imágenes entregadas a los viewports conservan buffers independientes.

`internal/mpr/cache.go` reutiliza un buffer al escribir cada derivado. La escritura síncrona de un corte termina antes de llenar el buffer con el siguiente. En el fantoma axial de 128 MiB, las dos series derivadas tienen 2.048 cortes y cada corte ocupa 128 KiB de píxeles. El buffer para copiarlos se reserva una sola vez. Antes se reservaban en total 256 MiB para esos 2.048 buffers a lo largo de la construcción de la caché, además de las demás asignaciones y del volumen vivo.

En Linux amd64 con Xvfb, el visor anterior y el candidato reconstruyeron 64 cortes de 1024 × 1024 y 16 bits. Coincidieron los hashes del volumen de 134.217.728 bytes, los píxeles y los atributos geométricos de los 2.048 derivados, y los píxeles de las capturas del MPR ortogonal 2D y 3D. Las capturas se conservaron en el laboratorio temporal. [Comparación de píxeles](mpr-pixel-comparison.txt)

### Microbenchmark

`BenchmarkVolume` usa un fantoma axial de 512 × 512 × 64 y 16 bits. Los datos están en memoria y la construcción genera los UID derivados. Las medianas proceden de tres repeticiones en el Pentium G6405 con `-cpu=2`.

| Operación | Anterior | Con copia por filas |
| --- | ---: | ---: |
| Construir volumen de 32 MiB | 246,09 ms | 12,66 ms |
| Extraer axial | 1,743 ms | 0,105 ms |
| Extraer coronal | 0,232 ms | 0,018 ms |
| Extraer sagital | 1,021 ms | 0,809 ms |

Los tiempos corresponden al procesamiento de memoria y metadatos del microbenchmark. [Antes](bench-before.txt) · [Después](bench-after.txt)

Pasaron la suite Go, vet, race focal de MPR y escritorio, y las pruebas geométricas y de integración Windows 386 bajo Wine 11.21. Se compilaron y auditaron Linux amd64 y Windows 386. Un paquete Linux recién extraído en una ruta Unicode se inició sin argumentos desde otro directorio en Fedora 45 amd64 con Xvfb, sin emulación de CPU. Los ocho grises de NATIVE8 coincidieron al seleccionar la serie desde **Mi biblioteca**. El binario de prueba Linux tiene SHA-256 `2901b317a73ca6fe226c8bfdecadcf68c73aede006735f3e4848c760609fb993`.
