# Asignaciones del explorador al filtrar series

## TASK-013 y REQ-017, 019, 023

En el perfil exploratorio anterior, la reconstrucción del explorador concentró 1,79 GiB de los 2,06 GiB de asignaciones muestreadas en 30 ciclos. Se contaron asignaciones acumuladas, aunque los objetos ya se hubieran liberado. Dos caminos recurrentes fueron el recálculo de rótulos RichText y la rasterización de iconos SVG durante el refresco de tarjetas.

`internal/ui/browser/card.go` actualiza el borde, el título o el contador cuando cambia cada elemento. `internal/ui/browser/sidebar.go` aplica un solo refresco al contenido desplazable y conserva los selectores si sus opciones y el valor seleccionado coinciden. Las miniaturas mantienen su invalidación por versión y las tarjetas descartadas liberan sus referencias.

`TestSeriesCardKeepsPlaceholderOnStyleChange` reprodujo tres lecturas del recurso SVG al cambiar la selección y repetir el filtro con la misma tarjeta. Con la corrección verifica cero lecturas adicionales. [Fallo reproducido](regression-before.txt)

## Microbenchmark

Fedora 45 amd64, Pentium G6405, driver de prueba de Fyne, Go 1.27.4. Cada operación de `BenchmarkSeriesSearch` alterna una búsqueda que muestra cuatro series con otra que muestra una. Cada tanda tiene tres repeticiones y se reporta la mediana.

| Versión | Tiempo por operación | Bytes por operación | Asignaciones por operación |
| --- | ---: | ---: | ---: |
| Anterior | 12,28 ms | 4.713.946 | 13.615 |
| Con la corrección | 2,73 ms | 962.014 | 1.541 |

La reducción medida en bytes fue de 79,6 %. El microbenchmark mide las asignaciones del explorador con el driver de prueba. [Datos anteriores](bench-before.txt) · [Datos nuevos](bench-after.txt)

## Verificación de integración

Pasaron la suite Go y vet con `ci no_animations`, race focal de explorador y escritorio y las pruebas de ambos paquetes sin `ci` en Linux. Las pruebas de series, biblioteca y MPR pasaron en Windows 386 bajo Wine 11.21. Se compilaron y auditaron Linux amd64 y Windows 386. El ZIP de Linux se extrajo en una ruta Unicode y el visor se inició sin argumentos desde otro directorio. La selección desde **Mi biblioteca** reprodujo los ocho grises NATIVE8 `[0, 0, 20, 64, 143, 144, 236, 255]` en Fedora 45 amd64 con Xvfb, sin emulación de CPU.

## Memoria del proceso

`scripts/qa/stress-gui.sh` verificó cuatro originales de 3000 × 3000 y 16 bits por sus grises centrales, en Fedora 45 amd64 con render por software en Xvfb. La ventana fue de 960 × 640 y se limitó el grupo de ensayo a 2 GiB en un equipo con 16 GiB. Los procesos conservaron la política de GC predeterminada. El primer intento de lanzar el binario nuevo en el mismo número de pantalla se interrumpió antes de crear la ventana por un error al abrir X11. La repetición estrenó otra pantalla virtual.

| Versión tras 20 ciclos | RSS en reposo | PSS en reposo | CPU en tres segundos |
| --- | ---: | ---: | ---: |
| Anterior | 386.692 KiB | 343.048 KiB | 0,67 % |
| Con la corrección | 383.060 KiB | 339.425 KiB | 0,67 % |

Los dos procesos terminaron con los cuatro grises verificados y cero OOM. [Anterior](stress-before-20.txt) · [Con la corrección](stress-after-20.txt)

Una corrida de 20 ciclos con Bajo consumo activado midió 389.640 KiB de RSS y 0,67 % de CPU en reposo. Se ejecutó mientras corría el ensayo largo en otra pantalla y en otro cgroup. El RSS medido superó la meta de 300 MB. [Bajo consumo](stress-low-power-20.txt)

La corrida larga completó 100 ciclos y verificó los cuatro grises sin OOM. En reposo midió 428.080 KiB de RSS, 384.439 KiB de PSS y 0,67 % de CPU. El RSS de la corrida larga anterior fue 398.060 KiB. Entre ambas mediciones cambiaron la duración y las tareas concurrentes, y la corrida actual no confirma una mejora de memoria global. El ejecutable de esta prueba mide 34.534.640 bytes y su SHA-256 es `1ac8d335d7b730fc18227785fce51c8b45458e9dab98a623355a2bf2ee44b065`. Se conservó como compilación de prueba. [Registro de 100 ciclos](stress-after-100.txt) · [Evidencia anterior](../2026-12-03-resources/README.md)

Una prueba exploratoria de 20 ciclos con `FYNE_CACHE=15s` midió 371.864 KiB de RSS y 0,67 % de CPU en reposo, con los cuatro grises verificados. El RSS quedó por encima de la meta. Se conserva la caducidad predeterminada de Fyne para la aplicación. [Prueba de caducidad de caché](stress-fyne-cache-15s.txt)
