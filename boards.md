# Tablero

Estados permitidos: BACKLOG, TODO, IN PROGRESS, TESTING, BLOCKED, DONE. P0 crítica, P1 importante, P2 mejora, P3 futura.

**V1 del visor DICOM.** 22 tareas abiertas, con 13 en verificación. La preparación local de 0.1.2 (REL-003), la navegación por subcarpetas (UI-082 y UI-083) y las actualizaciones de los README figuran en el [registro de tareas completadas](docs/fix.md#tareas-cerradas). [Pendientes actuales](#pendientes-actuales)

|ID|REQ|Tarea|Prio.|Estado|Depende|Criterio y pruebas requeridas|Resultado / observaciones|
|---|---|---|---|---|---|---|---|
|UI-074|009,015,063,067,070|Añadir medición de área con elipses y círculos|P1|TODO|UI-023|Verificar geometría con distinto espaciado por eje, selección, transformaciones y conservación por corte.|Pendiente.|
|UI-075|015,017,047,054,067|Mostrar estadísticas de píxeles dentro de una región|P1|TODO|UI-074|Verificar mínimo, máximo, media y desviación estándar con muestras conocidas, unidades correctas y exclusión del padding.|Pendiente.|
|UI-076|009,033–036,063|Exportar la vista activa en PNG y JPEG|P1|TODO|UI-023|Verificar coincidencia con la presentación visible, selección de destino, cancelación y tratamiento explícito de las anotaciones.|Nuevo formato de salida por especificar.|
|UI-077|015,038,067,070|Guardar y recuperar mediciones entre sesiones|P2|BACKLOG|UI-023|Definir el almacenamiento y verificar reapertura, versionado por imagen y conservación de originales.|Requiere ampliar el alcance de persistencia de REQ-070.|
|MPR-014|017,020,042,054|Evaluar reconstrucción multiplanar oblicua|P2|BACKLOG|MPR-006|Definir geometría e interpolación y contrastar planos conocidos con una referencia independiente.|Requiere ampliar el alcance de REQ-042.|
|MPR-015|017,019,042,054|Evaluar proyecciones MIP y MinIP de espesor ajustable|P2|BACKLOG|MPR-006|Verificar máximos y mínimos sobre volúmenes de referencia, límites del espesor y cancelación.|Requiere ampliar el alcance de REQ-042.|
|OPT-002|014,017–020,024|Reducir pausas al recorrer cortes y actualizar miniaturas|P1|TODO|TASK-013|Medir latencia típica y picos, y verificar que el corte visible y las miniaturas sigan siendo correctos.|Pendiente.|
|OPT-003|007,017,019–021,024|Evitar reconstrucciones repetidas en el Explorador DICOM|P1|TODO|TASK-007|Medir asignaciones y tiempo con resultados idénticos, y verificar filtros, selección y publicación por lotes.|Pendiente.|
|OPT-004|017,019,020,023–024|Acotar el consumo de memoria con varias vistas grandes|P1|TODO|TASK-013|Medir RSS, PSS y memoria Go durante navegación y después de cerrar, con renderizado por software y por hardware.|Pendiente.|
|MPR-012|009,017,042|Reproducir el fallo informado de MPR en la distribución habitual|P0|TESTING|MPR-011|Probar MPR 2D/3D, errores de geometría y reproducir el problema informado.|Verificados localmente el aviso, la continuación, la proyección y el límite de Bajo consumo. Pendiente confirmar cuál corresponde al fallo observado. [Evidencia sintética](docs/evidence/2026-12-04-mpr012/README.md).|
|TASK-004|003,025|Dependencias|P0|TESTING|002|Inventario PE/ELF/Mach-O por artefacto|readelf, ldd, objdump y sección .rsrc verificados en cinco ejecutables. Auditoría Mach-O pendiente.|
|TASK-005|008,026|Portabilidad|P0|TESTING|004|Modo portable, entorno limpio y ubicaciones externas|Paquete Linux ejecutado en Debian 12 limpio, UID 1000, montaje de sólo lectura, sin red, Go ni GCC. Medios físicos y equipos nativos pendientes.|
|TASK-009|005,008,016|Integración de escritorio|P0|TESTING|002|Rutas, temas, accesos, preferencias y atajos en cada SO|XDG y registro de preferencias portables probados. Falta la matriz nativa de Known Folders, Finder y escalado.|
|TASK-010|013,014|Píxeles y navegación|P0|TESTING|006|Comparar valores con implementación independiente|CR pública decodificada y valores por píxel y dos LUT comparados con pydicom. Faltan otros equipos, perfiles y pantallas.|
|TASK-013|007,013,017–019,023,040,042|Recursos|P0|TESTING|002|Medir caché, RSS y CPU, estrés y presupuestos|Construcción MPR de 32 MiB en 12,66 ms frente a 246,09 ms en el microbenchmark. Con el límite de Go de 128 MiB, el ensayo diagnóstico 2D terminó 100 ciclos en 311.216 KiB de RSS y con cero OOM. Las metas globales de RSS y latencia siguen abiertas. [Mediciones](docs/evidence/2026-12-03-mpr-memory/README.md)|
|TASK-014|020,022,026|Validación multiplataforma|P0|TESTING|007–013|Cobertura, fuzz, race, pruebas nativas y manuales|QA-001 verificó suite y detector de carreras en Linux amd64, suite Linux 386 y ambas arquitecturas Windows bajo Wine. Cobertura de 84,3 %, fuzz y referencia independiente. Pendientes equipos nativos.|
|TASK-015|024–026|Binarios, CI y paquetes|P0|TESTING|003,004|Empaquetar, auditar, verificar SHA-256 y ejecutar por SO|Cinco artefactos locales con recursos y SHA-256. Falta generar y ejecutar ambos .app en macOS.|
|PORT-010|033|Generación DICOMDIR|P1|TESTING|PORT-008|Registros, referencias y validación independiente|RecordInUseFlag corregido a US. Validado con pydicom en modo optimizado y dicom3tools 2026 en CR. Pendiente validar perfiles por clase y medio.|
|PORT-011|035|Paquete con visor y estudios|P0|TESTING|PORT-007|Plataforma y permisos, selección exacta, ejecución limpia|Se generaron desde Linux paquetes para cinco arquitecturas usando binarios locales y comprobando hashes, selección y permisos. Paquete Linux probado sin red y paquetes Windows x86 y x64 extraídos en rutas Unicode y abiertos en Wine desde Mi biblioteca. Faltan paquetes macOS y ejecución nativa en Windows.|
|PORT-014|034,040|Medir importación y exportación|P0|TESTING|PORT-005,007|Benchmarks reproducibles con recursos y medios|Cuatro originales de 18 MB en tmpfs. Verificados tiempo, CPU y pico RSS por modo de ZIP, importación y paquete. Pendientes HDD, USB y sesiones de horas.|
|PORT-015|026,040|Pruebas de portabilidad|P0|TESTING|PORT-011|USB, FAT32, sólo lectura, traslado y cinco SO/arquitecturas|Linux invitado con FAT32, traslado Unicode, sólo lectura y selección desde Mi biblioteca. ENOSPC durante tres tipos de transferencia y desconexión USB virtual verificados. Pendientes hardware USB y validación nativa en Windows y macOS.|
|UI-003|003,005,024–026|Sustituir el icono del visor por icono.png|P1|TESTING|TASK-015|Comprobar el icono de ventana, los recursos PE y los bundles macOS|Coincidencia de 65.536 píxeles en X11 y siete tamaños verificados en ambos PE. ICNS y plist comprobados con Fyne y un ejecutable de prueba. Pendientes los bundles del visor y Finder en macOS.|

## Pendientes actuales

- **Plataformas y paquetes (TASK-004, TASK-005, TASK-009, TASK-014, TASK-015, PORT-011, PORT-015 y UI-003).** Faltan la auditoría Mach-O, los paquetes y validaciones nativas de macOS, la ejecución en Windows limpio y la matriz de integración de escritorio. Quedan pruebas en medios físicos.
- **Presentación y DICOMDIR (TASK-010 y PORT-010).** Faltan pruebas en otros equipos, pantallas, perfiles DICOM y medios.
- **Recursos y transferencias (TASK-013 y PORT-014).** Quedan mediciones en equipos de 2 GB, HDD y USB, sesiones largas y metas de RSS en reposo y latencia de interacción.

TASK-013 continúa en TESTING. Pasaron la lectura parcial y completa de cabeceras, el ciclo ZIP y la comparación con pydicom de las 3.766.400 muestras originales y sus grises en la CR pública. Se completaron 50 arranques con bibliotecas sintéticas sobre NVMe. Con 1000 estudios, la selección antes de incorporar el árbol de carpetas tardó una mediana de 1,139 s en frío y 0,775 s en caliente. La CPU quedó por debajo de 1 % en las muestras finales de tres y treinta segundos con cuatro vistas en Xvfb. Faltan las mediciones sobre HDD, USB y un equipo físico de 2 GB. [Mediciones reproducibles](docs/development/PERFORMANCE.md).

TASK-015 y PORT-015 permanecen en TESTING. Se verificaron FAT32 de sólo lectura, volumen lleno durante la copia y retirada de un USB virtual. Los cinco paquetes compilados mostraron los ocho grises de referencia al seleccionar el estudio en Mi biblioteca. Windows x86 y x64 se probaron en Wine y Linux ARM64 mediante QEMU. La siguiente validación requiere medios físicos, Windows limpio y macOS nativo.

## Próximas tareas

1. Completar la validación gráfica nativa de macOS y repetir las pruebas en equipos limpios sin toolchain.
2. Probar memorias USB físicas, cambio real de letra de unidad en Windows, desconexión física y recuperaciones en red.
3. Medir RSS y respuesta en un equipo físico de 2 GB y repetir la selección en bibliotecas de HDD y USB con datos fríos.
4. Ampliar validaciones sobre perfiles DICOM, pantallas y compatibilidad que aún figuran en TESTING.

## Errores conocidos

El ejecutable ELF requiere libwayland-client incluso al usar X11. En Weston headless sin wl_seat se observó una caída dentro de glfwInit al forzar Wayland. La prueba Wayland con dispositivos de entrada de un compositor anidado llegó a presentar la ventana. En un escritorio sin D-Bus pueden faltar avisos de cambio de tema. La meta en vacío sigue abierta con GPU integrada y con Mesa software. Una radiografía de 18 MB cumplió la meta con aceleración Intel.

## Bloqueos técnicos

Las compilaciones y pruebas nativas de Windows pasaron en GitHub Actions. Queda pendiente verificarlas en una instalación limpia fuera del entorno de CI. En macOS Intel, el ejecutor de GitHub careció del formato OpenGL requerido para abrir la ventana. Quedan pendientes la validación gráfica de los dos destinos macOS, la firma y la notarización.

## Deuda técnica

Verificar posición de ventana, varias pantallas y presentación en un monitor 4K real. Completar el catálogo de traducciones y ampliar cobertura de perfiles DICOM. Ampliar perfiles DICOMDIR e interoperabilidad de objetos no visualizables.

## Decisiones pendientes

El índice persistente se reconsiderará sólo si el escaneo medido sobre medios lentos lo justifica. El formato AppImage y el bundle universal de macOS son opcionales.
