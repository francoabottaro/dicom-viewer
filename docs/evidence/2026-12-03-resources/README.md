# Memoria y CPU en reposo del visor

## Corrección y verificación

TASK-013, REQ-017 y REQ-019. El HUD conserva sus objetos de las reglas cuando Fyne vuelve a ejecutar el layout con el mismo tamaño y los mismos datos. El cambio evita volver a calcular posiciones, recrear las líneas y etiquetas y refrescar los bloques en ese caso. Los cambios de tamaño y calibración siguen aplicándose. `TestHUDReusesUnchangedLayout` fallaba con el layout anterior y pasa con el corregido. La prueba comprueba identidad de objetos, actualización tras un cambio de tamaño y ocultación al quedar sin calibración.

Luego de ocho ciclos con el HUD corregido, una compilación de diagnóstico registró 16 solicitudes de repintado en dos segundos de reposo con la cola de actividad vacía. Las 16 tenían como origen `entryCursorAnimation` de Fyne. Los scripts de compilación y `make run` usan ahora el tag `no_animations`. El cursor de edición permanece visible y fijo. Los indicadores de carga muestran tres puntos estáticos y conservan el texto de la operación. La repetición corta con este tag bajó de 62 a tres ticks de CPU en tres segundos.

Pasaron `go test -tags 'ci no_animations' -count=1 ./...`, `go vet -tags 'ci no_animations' ./...` y las 17 pruebas de scripts. También pasaron el detector de carreras de `internal/ui/viewer` e `internal/ui/desktop` y las pruebas nativas sin tags de dichos paquetes, `internal/ui/mprview` e `internal/mpr`. Se compilaron y auditaron Linux amd64 y Windows 386. Con el binario Linux se abrió el fantoma de 64 cortes con pasos redondeados y se comprobó el paso de MPR ortogonal 2D a 3D y vuelta, con los tres planos y las reglas visibles. Windows se verificó por compilación para este cambio.

El paquete Linux extraído en una ruta Unicode abrió sin argumentos desde `/`. Al seleccionar el estudio en **Mi biblioteca**, el comparador verificó los ocho grises NATIVE8 `[0, 0, 20, 64, 143, 144, 236, 255]` en Fedora 45 amd64 con Xvfb, sin emulación de CPU. El ejecutable Linux mide 34.530.544 bytes y su SHA-256 es `4d51e0f2d15776c75c3bc3398ed62d1cc072875016e208f22ae844ae1606f4b2`.

## Cien ciclos del visor

Fedora 45 amd64, Pentium G6405, Xvfb a 1440 × 1000 con render por software, ventana de 960 × 640 y cgroup de 2 GiB en un equipo de 16 GiB. Se usó `scripts/qa/stress-gui.sh` con cuatro originales sintéticos de 3000 × 3000 y 16 bits. El script confirmó los cuatro grises centrales antes del muestreo en reposo y durante los ciclos.

| Binario | RSS en reposo tras 100 ciclos |
| --- | ---: |
| [QA-001](../2026-12-03-qa001/README.md) | 716.052 KiB |
| [Corrección de tarjetas descartadas](../2026-12-03-board-followup/README.md) | 424.192 KiB |
| Tras reutilizar el layout del HUD | 406.004 KiB |
| Compilación final con cursor fijo | 398.060 KiB |

El binario final alcanzó 398.060 KiB de RSS y 340.076 KiB de PSS en reposo. El pico del grupo fue de 443.613.184 bytes, con cero OOM. La reducción observada del RSS final es de un 6,2 % frente a la corrección de tarjetas y un 44,4 % frente a QA-001. El RSS medido sigue por encima de la meta de 300 MB con cuatro imágenes. Hubo tareas concurrentes durante las corridas, por lo que sus tiempos no se usan para comparar velocidad. [Corrida intermedia de 100 ciclos](stress-hud-100.txt) · [Corrida final de 100 ciclos](stress-final-100.txt)

En reposo, la corrida intermedia registró 61 ticks en tres segundos y la final un tick, equivalentes a un 20,3 % y un 0,33 % de un núcleo a 100 Hz. En la repetición de ocho ciclos con una ventana de muestreo de 30 segundos, el binario final registró 20 ticks, equivalentes al 0,67 %. El ensayo volvió a comprobar los cuatro grises después del muestreo. [Registro de 30 segundos](stress-idle-30s.txt)

En un KWin virtual aislado con XWayland y OpenGL acelerado por Intel UHD Graphics 610, el binario final midió 146.800 KiB y 0,8 % en cinco segundos con la biblioteca vacía. Con un original verificado de 3000 × 3000 midió 191.664 KiB y 0,4 %. Ambos RSS superan sus metas de 80 y 160 MB. El ensayo acelerado de cuatro imágenes de la compilación intermedia no pasó la comprobación de identidad de los cuatro grises. [Registro de Intel](idle-intel.txt)

## Perfil de diagnóstico

Con el binario tras la corrección de tarjetas y una compilación temporal para muestrear el heap, los objetos vivos medidos tras GC crecieron de 100.082.608 a 108.665.760 bytes en 30 ciclos. El perfil contenía unos 69 MiB de los cuatro originales y unos 20 MiB de fuentes de Fyne. Forzar la devolución de páginas libres al sistema al final redujo el RSS de 389.784 a 304.572 KiB. La operación permite estimar la contribución de páginas libres retenidas por Go y sólo se usó para el diagnóstico.

En ensayos exploratorios de 20 ciclos sobre Xvfb sin la corrección del HUD, el RSS final fue 385.072 KiB con valores por defecto, 335.628 KiB con `GOGC=50`, 310.644 KiB con `GOGC=25` y 288.696 KiB con `GOMEMLIMIT=128MiB`. Este último ensayo cubrió cuatro originales 2D. El presupuesto de un volumen MPR puede superar ese límite flexible, y estas observaciones no validan su efecto sobre MPR o la latencia. La aplicación conserva la política de GC del entorno.

## Navegación

`scripts/bench/bench-navigation.py --verify-continuity` completó 60 transiciones en archivos nativos, ZIP Store y ZIP Deflate. Las 1.539 lecturas del viewport conservaron el cuadro previo o mostraron el siguiente, con el gris final esperado en cada transición. [Registro de continuidad](navigation-continuity.json)

Tres repeticiones adicionales de 20 transiciones por origen sobre Xvfb dieron una mediana de las medianas de 59,2 ms en archivos nativos, 78,9 ms en ZIP Store y 89,9 ms en ZIP Deflate. El objetivo preferente de 50 ms sigue abierto en este entorno. Quedan la latencia en pantalla física y las mediciones en HDD, USB y hardware físico de 2 GB. [Registro de latencia](navigation-latency.json)
