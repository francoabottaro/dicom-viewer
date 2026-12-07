# Verificación del visor del 3 de diciembre de 2026

QA-001 revisa las tareas del tablero con el árbol de trabajo posterior a MPR-008. Las pruebas gráficas usaron fantomas sintéticos. La prueba de fidelidad de DICOM usó la radiografía pública del workflow, con su SHA-256 verificado.

## Suite y controles

| Verificación | Resultado |
|---|---|
| Linux amd64 con Fyne de escritorio en Debian 12.15 bajo Xvfb | `go test -count=1 ./...`, `go vet ./...` y `go test -race -count=1 ./...` correctos |
| Linux amd64 con driver de pruebas | Suite y vet con `-tags ci` correctos |
| Cobertura global instrumentada de sentencias | 84,3 % en la suite Linux de escritorio |
| Fuzz durante 10 s por objetivo | 52.825 ejecuciones DICOM y 548.855 ZIP, sin fallos |
| Herramientas y documentación | 17 regresiones Python, formato Go, sintaxis Bash y enlaces locales comprobados |
| Dependencias | Govulncheck sin avisos alcanzables. El escaneo halló avisos en paquetes importados y módulos requeridos sin llamadas detectadas a los símbolos afectados. |
| DICOMDIR | pydicom verificó estructura, referencias relativas, UID y SHA-256 de las dos instancias exportadas. Pasó también con `python -O`. |

La auditoría detectó tres fallos de las herramientas de verificación.

- `artifacts.py` rechazaba destinos explícitos después de `--dist`. Se habilitaron argumentos intercalados y se añadió una prueba que empaqueta un destino con esa sintaxis.
- El smoke Linux podía quedar en **Estudios abiertos** por depender del foco y de la tecla de flecha. El smoke ahora elige **Mi biblioteca** de forma explícita en Linux y Wine. La comprobación sigue exigiendo píxeles en el viewport.
- El harness FAT32 fijaba el temporal de todo el proceso en FAT. La extracción Deflate se rechazaba al exigir permisos privados. Los casos de transferencia ahora escriben sus archivos de prueba en FAT y usan el temporal privado del sistema para la extracción.

## Portabilidad y escritorio

El paquete Linux amd64 se descomprimió en una ruta con Unicode, se abrió sin argumentos desde `/` y se seleccionó el estudio desde **Mi biblioteca**. En Fedora 45 amd64 con Xvfb y en Debian 12.15 con UID 1000, sin red, sin Go ni GCC y con el paquete montado en solo lectura, los ocho grises fueron `[0, 0, 20, 64, 143, 144, 236, 255]`. NATIVE16 abrió en el smoke de escritorio. Los SHA-256 del `dist` existente y de la distribución aislada Linux amd64 y Windows 386/amd64 se verificaron.

Un FAT32 desechable de 128 MiB montado en un contenedor privilegiado sirvió para ensayar como UID 1000. Pasaron importación y reimportación, File-set, cancelación, sustitución de originales, límite de tamaño de archivo, falta de espacio en importación y exportación, y lectura tras remontar en solo lectura. `fsck.fat -n` terminó correctamente. También pasaron volumen tmpfs de 1 MiB y almacenamiento de sesión sobre un origen protegido. Esta evidencia corresponde a un montaje de prueba del kernel Linux. La retirada de un dispositivo físico sigue pendiente.

Se compilaron y auditaron Windows 386 y amd64, Linux amd64, Linux 386 y Linux arm64. Las pruebas de empaquetado verificaron los cinco destinos. Linux 386 ejecutó la suite Go con el driver de pruebas y el paquete mostró los ocho grises de NATIVE8 desde Mi biblioteca en Debian multiarch. Las dos arquitecturas Windows ejecutaron la suite Go bajo Wine y los paquetes abrieron sin argumentos en rutas Unicode, con los ocho grises exactos. Los ensayos de cambio de letra R:/S: y resolución de la ubicación del ejecutable pasaron en ambos Windows bajo Wine.

Linux arm64 abrió el escritorio bajo QEMU 7.2.22 y mostró la serie en Mi biblioteca. El comparador no obtuvo los ocho grises del viewport en el tiempo asignado. La validación gráfica de ese paquete sigue abierta. Windows nativo, los dos macOS, las pantallas y los medios extraíbles físicos conservan sus verificaciones pendientes.

## MPR

En el fantoma sintético redondeado de 64 cortes se observaron abiertos MPR ortogonal 2D y la proyección 3D. Al solicitar MPR durante la indexación se observó un rechazo por contar solo con un corte, aunque el catálogo después mostró los 64. La apertura tras completar el escaneo funcionó. El tablero registra el momento de apertura como tarea separada de la validación del espaciado.

`dciodvfy` de Debian, versión 20220618093127, devolvió errores de `Laterality` y `PatientOrientation` en dos objetos Secondary Capture del fantoma. También advirtió sobre atributos geométricos. La tabla A.8-1 de PS3.3 2026c incluye Image Plane y Frame of Reference bajo sus condiciones. Las advertencias de una herramienta anterior requieren contrastarse con la edición aplicable. [Definición Secondary Capture en PS3.3 2026c](https://dicom.nema.org/medical/dicom/2026c/output/chtml/part03/sect_A.8.html)

El binario de `dciodvfy` de noviembre de 2026 terminó bajo Wine con código 5 sin diagnóstico de IOD. MPR-010 conserva el contraste de atributos condicionales y la conformidad independiente en verificación. [Registro coronal](iod-coronal-2022.txt) · [Registro sagital](iod-sagital-2022.txt)

## Recursos

La prueba de estrés en Fedora 45 amd64, Pentium G6405, Xvfb y un límite de grupo de 2 GiB completó 100 ciclos con verificación de los cuatro fantomas de 3000 × 3000. El RSS del visor pasó de 318.596 KiB al inicio a 716.052 KiB tras 100 ciclos y permaneció en ese valor en la muestra posterior. El máximo del grupo fue 820.539.392 bytes y hubo cero OOM. La prueba de estabilidad pasó y el consumo observado superó el objetivo de REQ-019. El límite de grupo no equivale a un equipo físico de 2 GB. Se ejecutaron verificaciones concurrentes durante este ensayo, por lo que su tiempo no se usa como comparación de velocidad. [Registro de estrés](stress-100.txt)

La prueba de continuidad verificó 60 transiciones y 1.641 muestras del viewport en carpeta, ZIP Store y ZIP Deflate. Las tres repeticiones por origen dieron medianas de navegación de 75,52 ms, 76,21 ms y 75,57 ms, respectivamente. Las tres superaron el objetivo preferente de 50 ms. Pasaron 62 casos de benchmarks Go y los perfiles breves de presentación y fuentes. [Navegación](navigation.json) · [Continuidad](continuity.json) · [Presentación](display.json) · [Fuentes](sources.json)

## Arranque en NVMe

Tres pares por escenario compararon el ejecutable previo a OPT-001 con el de QA-001. En vacío se midió el tiempo hasta la primera ventana pintada. Con estudios se midió hasta la selección visible. El RSS mediano en vacío del ejecutable de QA-001 fue de 176.684 KiB. El caso de 100 estudios en caliente volvió a mostrar un aumento de tiempo. [Resultados originales](startup.csv)

| Escenario | Previo a OPT-001 | QA-001 | Variación |
|---|---:|---:|---:|
| En vacío | 232,4 ms | 233,2 ms | +0,3 % |
| 100 estudios con caché fría | 1789,7 ms | 1770,4 ms | −1,1 % |
| 100 estudios con caché caliente | 1756,4 ms | 1909,9 ms | +8,7 % |
| 1000 estudios con caché fría | 3245,5 ms | 3371,7 ms | +3,9 % |
| 1000 estudios con caché caliente | 2925,8 ms | 2830,9 ms | −3,2 % |
