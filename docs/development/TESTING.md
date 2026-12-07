# Verificación reproducible

La ruta vigente de las pruebas de integración gráfica es `./internal/ui/home/shell`. Para todos los componentes de Fyne use `./internal/ui/...`. Los informes históricos conservan las rutas de aquella ejecución. El control de arquitectura se ejecuta con `go test ./internal -run TestLayerDependencies`. [Mapa de capas](ARCHITECTURE.md).

La verificación de MAINT-007 registra la matriz de dependencias, los formatos y recursos contrastados, las compilaciones y la apertura portable en Linux y Wine 386. [Resultados](../evidence/2026-12-04-maint007/README.md).

## Revisión del tablero · QA-001

La verificación del 03-12-2026 registra la suite, el detector de carreras, la cobertura, fuzz, binarios y paquetes, pruebas FAT32, estrés y hallazgos de MPR. Incluye las condiciones de ejecución y las verificaciones pendientes. [Evidencia de QA-001](../evidence/2026-12-03-qa001/README.md)

## Continuidad y eliminación de trabajo repetido · OPT-001

REQ-014,017,019–024,040,042,050,054,064,070. Se conservan las regresiones previas; dos detectaron que la primera deduplicación de render omitía el refresco explícito y la preparación de vecinos tras reset. Se corrigieron sin retirar sus aserciones. Las pruebas nuevas comprueban orden clínico, límites de origen y salto de opacos; snapshots inmutables; raster original estable al filtrar/refrescar UI; celdas residentes con10000 cortes y selección visible; muestras/rasters MPR reutilizados y volumen liberado al cerrar; objetos de marcas confirmadas estables durante el borrador; misma codificación JSON en destino normal/fallback. La regresión Python reproduce un descendiente resistente a TERM cuando el padre ya terminó.

El [informe y registros OPT-001](../evidence/2026-12-02-opt001/README.md) separan antes/después, mediciones intermedias y resultados finales. Las comparaciones usan el mismo corpus y harness con cinco repeticiones del motor y tres por escenario gráfico. La prueba adicional de continuidad se registra aparte: examina el área clínica entre cortes y rechaza imágenes vacías o inesperadas. Las capturas de trabajo permanecen fuera de docs. Se distinguen Linux nativo, Wine386 y verificaciones nativas Windows/macOS aún pendientes.

## Herramientas verificables · MAINT-004 / REQ-020–026,040,046,054,071

El 2026-12-02 se organizaron los scripts en build/qa/bench/fixtures/tests y se actualizaron Makefile, CI y referencias. El [catálogo de herramientas](SCRIPTS.md) especifica entradas, dependencias y alcance. `make test-scripts` pasó 15 regresiones: región clínica frente a miniaturas, niveles incorrectos, resultados vacíos/PASS sin benchmark, métricas de fuentes incompletas, artefactos ausentes o modificados, mezcla de fuentes, rutas fuera de dist, conservación de estudios al limpiar, ventanas ajenas, hijo que ignora SIGTERM y validación File-set normal y bajo Python -O.

En Fedora45/Linux amd64 se ejecutaron Go suite/vet completos con -tags ci, sintaxis de Bash/Python y enlaces Markdown. Compilación real en contenedor Linux con Go/MinGW de Linuxamd64, Windows386 y Windowsamd64; auditoría ELF/PE, empaquetado y ocho SHA del manifiesto incluyendo dos ejemplos con ejecutable coincidente. Todos estos artefactos se generaron en /var/tmp, sin sustituir dist ni sus estudios.

Los ejemplos nuevos se extrajeron en rutas Unicode con espacios, se abrieron sin argumentos desde `/` y se seleccionó el estudio desde Mi biblioteca: el verificador restringido al viewport confirmó NATIVE8 `[0,0,20,64,143,144,236,255]` en Linux/Xvfb y Windows386/Wine11.21, sin emulación CPU. Wine necesita WINEPREFIX dedicado; XDG sólo aísla las preferencias Fyne de Linux. La selección explícita de Mi biblioteca también se aplica si el visor ya abrió directamente su escritorio. El checker anterior podía encontrar una miniatura; estos resultados nuevos verifican el área clínica y no convierten retrospectivamente todas las capturas anteriores en evidencia equivalente.

Estrés funcional de dos ciclos con cuatro fantomas nuevos3000²: se espera el primer render y se verifican las identidades centrales32/77/121/166 antes de medir y tras cada ciclo. Una primera ejecución detectó una carrera entre ventana visible y primer render; se incorporó la espera, manteniendo el rechazo ante un panel incorrecto. Pasaron los harness de recursos (cuatro benchmarks, una repetición), fuentes (demand/full), navegación (carpeta/Store/Deflate,60 transiciones) y arranque (0/2 estudios, frío/caliente, bienvenida800×600 y escritorio960×640). El corpus ZIP de navegación se ordena para elegir el mismo primer corte. Son ensayos funcionales cortos, sin afirmación de mejora de rendimiento. File-set recién exportado pasó pydicom3.0.2 con Python -O.

Los [registros conservados de MAINT-004](../evidence/2026-12-02-maint004/README.md) incluyen métricas, arranque, logs Linux/Wine, auditoría, manifiesto y hashes. Se copiaron sin modificar los diez archivos disponibles del laboratorio y se añadió un inventario SHA-256 de esos registros. El log de la primera tanda conjunta conserva el rechazo de Wine; su repetición correcta está identificada por separado. Las capturas no se incorporan a docs. No se renovaron montajes FAT32, PowerShell, Windows nativo ni macOS; sus verificaciones nativas siguen pendientes donde correspondía. Las pruebas simuladas del lector File-set verifican control de validación bajo -O; la comprobación pydicom independiente se registra por separado.

## Reorganización de UI · MAINT-002 / REQ-017,021,022,044,064,070,071

El 2026-12-02 se extrajeron paquetes acíclicos y se dividieron los archivos de UI conservando las 41 funciones Test/Benchmark originales. Las pruebas de componentes están en sus paquetes; integración y helpers, en `internal/ui/desktop`. La ruta de integración de aquella ejecución era `./internal/ui/desktop`. La fachada `./internal/ui` conserva New/NewLauncher y no contiene pruebas.

`internal/session` añade TestSharedOriginalLifetime y TestConcurrentImages (REQ-017/044/064): original compartido entre dos leases, cierre y retención de caché acotada, original activo mayor que el presupuesto, reset sin perder lectores, rechazo de decode de un lease anterior y de prefetch de otra generación, y acceso concurrente con reset. Los tests existentes conservan sus comprobaciones usando Stats/Reset/Prefetch en lugar de acceder al mutex/LRU privados del escritorio.

Pasaron suite y vet completos con `-tags ci` en Fedora45/Linux amd64. Pasó `go test -race -tags ci ./internal/session ./internal/ui/... ./internal/measurement ./internal/help ./internal/i18n`, incluido el escritorio (93,355s en esa ejecución; no es un benchmark de interacción). El host no tiene cabeceras de desarrollo OpenGL/Wayland para compilar cmd/viewer sin tags; la suite y vet completos sin tags y la compilación Linux se verificaron en el contenedor de desarrollo Go1.27.4 existente, sobre la misma arquitectura y con Fyne real.

Se compiló el ejecutable de pruebas Windows386 con CGO/MinGW en ese contenedor. Desde `internal/ui/desktop` pasaron nueve regresiones en Wine: navegación continua, vida de la última vista, recientes/favoritos, idioma/mediciones/sesión, ayuda/foco, MPR, tutorial inferior, mediciones entre cortes y explorador de series. La primera ejecución manual desde la raíz falló por rutas de fixtures; se repitió desde el directorio del paquete, como hace go test. También se corrigió la profundidad de rutas de fixtures al trasladar los tests; no se retiraron aserciones. Wine no se presenta como Windows nativo.

TestPortablePackage generó `/var/tmp/maint002-portable/linux.zip` con el nuevo ejecutable. Se descomprimió en `linux portátil ñ`, se abrió sin argumentos desde `/` y se seleccionó NATIVE8 desde Mi biblioteca mediante scripts/qa/smoke-library.sh. Fedora45/Linux amd64/Xvfb nativo, sin emulación CPU: captura960×640 y ocho grises exactos `[0,0,20,64,143,144,236,255]`; captura en `/var/tmp/maint002-portable/linux.png`. Artefactos de verificación fuera de Git y de dist; no se actualizan ejecutables de distribución ni se amplía evidencia Windows/macOS nativa o de rendimiento.

## Tutorial inferior y separación de paneles · UI-024 / REQ-071

El tutorial se integra en el layout inferior encima del footer, sin PopUp ni overlay sobre la imagen. Abrir/cerrar refresca el Border raíz para que reserve/libere su altura en ese mismo evento; refrescar sólo el host dejaba inicialmente tamaño cero y era insuficiente. Las pestañas calculan su altura a partir de la fila real, incluidos accesorios MPR. Los desplegables propios se limitan entre pestañas y tutorial/footer.

`TestBottomTutorialPanelSeparation` usa archivos DICOM reales sintéticos, comprueba regiones disjuntas y acciones visibles en960×640,1200×760,1440×900, ES/EN, comparación2×2 y tres planos MPR. Verifica menú sin cruzar pestañas/tutorial, cambio de paso/idioma sin reemplazar imagen y cierre con volumen MPR intacto. Una primera ejecución detectó que el host aún tenía tamaño cero; se corrigió el refresco del padre y pasó la repetición. Tutorial inferior con fantoma (captura histórica retirada).

Pasan suite/vet completos ci y nativos Linux/Fyne; race focal de layout, idioma, ayudas, mediciones, MPR y HUD, más repetición race del test geométrico extendido. Siete regresiones Windows386/Wine pasan, incluida la nueva; no equivale a Windows nativo. Cinco binarios reconstruidos y revisión visual Linux/Xvfb con preferencias de prueba aisladas. Los dos ZIP finales, extraídos Unicode y abiertos sin argumentos desde `/`, seleccionados en Mi biblioteca, reproducen NATIVE8 exacto `[0,0,20,64,143,144,236,255]` en Linux nativo y Windows386/Wine, sin emulación CPU. Auditoría ELF/PE y doce SHA correctos; `/var/tmp/ui024-package.log` termina PACKAGE_EXIT=0. Logs `/var/tmp/ui024-verify.log`, `ui024-layout-final.log`, `ui024-native.log`, `ui024-build.log`, `ui024-wine.log` terminan0. No se atribuyen mejoras de rendimiento ni validaciones nativas Windows/macOS nuevas.

## Cuatro grupos, ayuda reservada y mediciones por corte · UI-023 / REQ-068–070

`TestStoreIsolationVersionAndBudget` valida snapshots profundos, IDs estables, imagen/versión separadas, puntos finitos, borradores rechazados y límite que conserva el estado anterior. `TestStoreConcurrentSnapshots` accede desde ocho goroutines. El presupuesto de4MiB contabiliza conservadoramente el contenido retenido; no es una medición del RSS del proceso.

Las pruebas del letrero fijo de UI-042–044 se actualizaron para el tooltip de UI-045. A 960 × 640, `TestDisplayMenuAndHelpTooltip` verifica el ancho liberado de la barra, el acceso a Pantalla completa y la conservación de la posición, el tamaño, el encuadre y el raster del corte. `TestHelpTooltipPlacementAndLowPower` cubre la posición junto al control y el menú, y la elipsis estática de Bajo consumo.

`TestHelpDelayUIAndKeyboardFocus` usa los eventos de botones, presets, zoom y filas de menú. Comprueba el cambio rápido de opción, el anclaje, la salida, el foco, los overlays y la relocalización del texto visible. `TestDelayCancelAndExit` verifica la generación del controlador y la cancelación de eventos pendientes.

`TestMeasurementsSurviveSliceNavigationAndSession` usa dos archivos Part10 sintéticos reales: Enter confirma, el color se recupera al navegar1→2→1, no se dibuja sobre otro corte, zoom/pan/W-L/redimensionado conservan coordenadas. Dos vistas comparten color/borrado; cerrar/reabrir pestaña recupera la marca. Una sustitución del archivo en la misma ruta invalida el estado anterior y se comprueba que el visor no alteró los bytes de prueba. Las regresiones anteriores de teclas/alias/tours/última vista siguen activas; las expectativas de cinco contenedores se cambian a siete por el requisito explícito de cuatro grupos.

Resultados finales UI-023: `go test ./...` y `go vet ./...` sin tags pasan en Linux/Fyne; suite/vet ci y race completo UI/i18n/help/measurement pasan. Tras anclar también los selectores, se repiten suite/vet completos y race focal de Store, estructura/ayuda, navegación de marcas y ciclo de vistas. Diez regresiones Windows386/Wine11.21 pasan, incluidas las dos nuevas. Cinco ejecutables y tres ejemplos actualizados atómicamente; auditoría ELF/PE y doce SHA correctos. Dos ZIP recién creados, extraídos en rutas Unicode/con espacios y abiertos sin argumentos desde `/`, seleccionados en Mi biblioteca, reproducen NATIVE8 `[0,0,20,64,143,144,236,255]` en Linux nativo y Wine x86 sin emulación CPU. El helper de escritorio se adapta a Search196 tras añadir24 de ayuda, sin cambiar el comparador de píxeles. Logs finales `/var/tmp/ui023-finalcheck.log`, `ui023-final-native.log`, `ui023-final-build.log`, `ui023-verify.log`, `ui023-wine-final.log` y `ui023-package.log`, todos terminados con código0. No se amplía la validación nativa Windows/macOS ni se afirman mejoras de RSS/FPS.

Inspección Linux/Fyne/Xvfb con fantoma: barra y ayuda fuera de la imagen (captura histórica retirada), ajustes agrupados debajo de las pestañas (captura histórica retirada), medición recuperada tras avanzar y volver (captura histórica retirada). Se trazaron dos puntos con ratón, Enter, rueda a33 y regreso a32; la línea y el valor70,92mm permanecen en su corte de origen. Las capturas contienen sólo datos artificiales. No se proyectan anotaciones2D entre cortes ni se añade soporte de medición MPR.

## Idioma, ayudas, mediciones y sesión · UI-022 / REQ-063–067

La petición sustituye la descarga automática de REQ-062: las pruebas históricas conservan cancelación/originales, pero esperan un catálogo de sesión retenido. `TestLastStudyViewLifetime` sigue usando cuatro DICOM reales, prueba cierre2D/MPR, build cancelado y biblioteca; ahora comprueba cambio ES/EN sin reconstruir volumen y conservación de fuentes externas y locales. `TestClinicalViewportAndFilmstrip` comprueba que un descubrimiento posterior conserva metadatos sin reabrir pestañas cerradas. La prueba con caché de un byte valida presupuesto, no retención obligatoria de una imagen mayor que el límite.

- `i18n`: paridad de claves ES/EN, entradas no vacías, copia defensiva, cambios/subscripción fuera del mutex, cancelación del observador, idioma inválido y acceso concurrente.
- `help`: demora, sustitución antes del umbral, salida, activación inmediata, generación vigente y cierre con timer pendiente.
- `measurement`: confirmación completa/incompleta, retirada del primer punto y color independiente. Los tests UI cubren Enter/Escape/Suprimir, foco en entradas, selección y puntos anclados tras zoom/pan/redimensionado.
- `TestLiveLanguageMeasurementsAndSession`: archivo Part10 sintético real, ventana/píxeles/marcas preservados al traducir, preset, preferencias Fyne, tutorial traducido en el mismo paso, Omitir persistido y reapertura desde catálogo sin incrementar scanID ni duplicar píxeles en caché.
- `TestHelpDelayUIAndKeyboardFocus`: despacho real por eventDriver, foco inmediato, ayuda EN, capa sin overlays y menús propios con cinco acciones e iconos; termina los cuatro pasos del tutorial.

Pasaron `go test ./...` y `go vet ./...` sin tags en Linux/Fyne, y suite/vet completos con `-tags ci` en el host. Pasó race completo UI/i18n/help/measurement; las últimas correcciones de textos, clases derivadas y limpieza de ayudas se verificaron con suite/vet completos y race focal. La tanda race intermedia que copiaba Select/Slider ya inicializados detectó pérdida de tema azul; se corrigió extendiendo estructuras nuevas y las comprobaciones finales pasan. Los primeros fallos de menú y cierre se adaptaron al requisito nuevo conservando verificaciones de imágenes, originales, cancelación y foco. No se retiraron pruebas para obtener verde.

Windows386/Wine11.21 pasa ocho regresiones: idioma/mediciones/sesión, timer/foco/tutorial, última vista, toolbar/footer, edición de texto/medición, HUD/filmstrip, MPR y rueda continua. No equivale a ejecución nativa Windows. Capturas Linux/Xvfb con fantoma sintético: ES (captura histórica retirada), EN (captura histórica retirada), Skip visible (captura histórica retirada) y última pestaña cerrada, serie disponible (captura histórica retirada). Las pruebas manuales verificaron cambio ES/EN en vivo y cierre/reapertura desde el lateral. No se incluyen datos de pacientes reales.

Distribución final UI-022: cinco binarios Linux amd64/386/arm64 y Windows386/amd64 y tres ejemplos actualizados. Auditoría ELF/PE, make package y doce SHA-256 correctos. Dos ZIP nuevos extraídos en rutas con espacios/Unicode, ejecutados sin argumentos desde `/` y seleccionados desde Mi biblioteca: NATIVE8 `[0,0,20,64,143,144,236,255]` exacto en Linux nativo y Windows386/Wine, sin emulación de CPU. Resultado final `/var/tmp/ui022-package.log`, `PACKAGE_EXIT=0`.

Las guías [ES](../user/GUIDE.es.md) y [EN](../user/GUIDE.en.md) documentan el ámbito2D de las mediciones, ayuda de menús nativos al activar (sus API no exponen hover), preferencias Fyne por usuario y posible decodificación de imágenes desalojadas de la caché. Logs locales finales: `/var/tmp/ui022-release-check.log`, `ui022-release-native.log`, `ui022-release-build.log`, `ui022-verify.log` y `ui022-wine.log`. No se atribuyen mejoras de RAM/FPS ni validación nativa Windows/macOS a este incremento.

## Toolbar, pie y cierre de vistas · UI-021 / REQ-060–062

La petición actual sustituye expresamente el pie ausente de UI-018 y la ubicación anterior de Mover/Zoom. `TestGroupedToolbarAndFooter` verifica tres grupos, separadores, ausencia de esos botones superiores, iconos de menús y color azul del slider; abre un DICOM real, compara porcentaje con HUD y preserva pan/W-L. `TestFooterZoomMath` comprueba ida/vuelta, límites y NaN/Inf. `TestLastStudyViewLifetime` construye cuatro DICOM sintéticos y comprueba MPR simple, supervivencia de MPR al cerrar2D, retorno explícito a2D, cierre final, cancelación en cola sin publicación tardía y biblioteca conservada. Incluye liberación de versiones antiguas en la caché de píxeles; no depende de medir el GC.

30/11/2026: pasan `go test ./...` y `go vet ./...` sin tags en Linux amd64/Fyne, y ambas suites con `-tags ci` en el host. Race completo de UI/imaging/viewport/mpr pasa; tras ajustar únicamente el color del slider y el icono de menú inicial se repiten suite/vet completos y las seis regresiones focales con race. Pasan seis regresiones del ejecutable de tests Windows386 bajo Wine11.21: zoom, estructura, ciclo de vistas, MPR, HUD/filmstrip y rueda continua. La revisión Linux/Xvfb confirma el deslizador azul, porcentaje idéntico al HUD, menú con iconos y arranque sin el aviso de CurrentApp anterior. Captura nativa con fantoma (captura histórica retirada).

Cinco binarios reconstruidos: Linux amd64/386/arm64 y Windows386/amd64. Auditoría ELF/PE y doce SHA-256 correctos. Dos ZIP recién generados se extraen en rutas con espacios/Unicode, se inician sin argumentos desde `/` y se selecciona NATIVE8 en Mi biblioteca: Linux nativo y Windows386/Wine reproducen exactamente `[0,0,20,64,143,144,236,255]`, sin emulación de CPU. No implica ejecución nativa Windows, Linux386/arm64 o macOS; esos ensayos siguen pendientes. No se anuncian nuevas cifras de RAM/FPS. Logs locales: `/var/tmp/ui021-finalverify.log`, `ui021-verify2.log`, `ui021-finalnative.log`, `ui021-finalbuild.log`, `ui021-wine-final.log` y `ui021-package.log`.

## Simplificación y nombre de Welcome · UI-020 / REQ-059

Sustituye explícitamente tres puntos/contador de UI-019: lápiz directo y clic derecho, Vaciar confirmado abajo. El paciente se extrae del DICOM; la aclaración del usuario descarta crear fichas o alterar metadatos y autoriza sólo el nombre visible de Welcome. `TestWelcomePatientNameOnly` usa un Part10 real sintético, edita por diálogo, comprueba cabecera, reinicio/reset y nombre original del viewport y bytes del archivo intactos. `TestWelcomePatientAliasPersistence` comprueba versión, claves hash, nombres/controles, límite del JSON realmente codificado, corrupción y fallback privado en destino bloqueado. El cierre guarda el snapshot final aunque se cancele una escritura pendiente.

`TestFolderNavigationAndLayouts` comprueba un clic sin cambiar ruta, doble clic que entra, Enter que navega y confirmación de archivo anidado. La inspección nativa de la ventana reprodujo ambas rutas con xdotool. Se adaptan las pruebas anteriores del picker al nuevo renderer y semántica por cambio explícito de requisito; no se eliminan verificaciones de comparación, ocultos, píxeles u originales. Las pruebas de bienvenida verifican botón inferior y ausencia de cantidad/menús de tres puntos. Los nombres sin identidad calificada aparecen en encabezados separados por origen; los alias nunca se usan para unir pacientes.

Pasan suite/vet completos ci y nativos Linux/Fyne, race completo UI/config y nueve regresiones finales Windows386/Wine11.21 (bienvenida, nombre de paciente, carpetas). Cinco ejecutables, auditoría ELF/PE, doce SHA-256 y dos ZIP finales Unicode/noargs desde `/` seleccionados en Mi biblioteca: NATIVE8 exacto `[0,0,20,64,143,144,236,255]` en Linux nativo y Wine x86, sin emulación de CPU. No se amplía la validación nativa Windows/macOS ni se anuncian mejoras medidas de rendimiento. Nombre sólo de Welcome (captura histórica retirada).

## Bienvenida revisada · UI-019 / REQ-055–058

Las pruebas anteriores de UI-013 se adaptan porque el usuario sustituye expresamente el pie ZIP/carpeta/DICOM, la apertura al primer clic y la expansión completa del historial. No se retiran comprobaciones de favoritos, alias, originales, arranque diferido, cierre/persistencia o aislamiento del visor.

`TestWelcomeMoreAndActionLayout` comprueba5/15/25/28 accesos, scroll conservado, filtro, tres acciones superiores y vaciado confirmado/cancelado con favoritos intactos. `TestWelcomePatientGroups` verifica ID/emisor, orígenes ambiguos, datos incompatibles, encabezados/collapse sin duplicación, pista pulsable del switch y recursos/colores claro/oscuro. `TestWelcomePreviewAndDisconnectedOrigin` usa Part10 sintético real, metadatos y miniatura, clic de selección/estrella sin apertura, doble clic, registro desconectado conservado, comparación2D y original sin cambios. Los tests de launcher verifican Enter, ventana única y ausencia de construcción anticipada del visor. `TestWelcomeLocationURLs` valida rutas POSIX, Windows con unidad, UNC, espacios y Unicode sin abrir programas externos. Config valida la preferencia nueva y ausencia de PHI persistida.

Los tests con previews usan eventApp/eventDriver para despachar fyne.Do en el hilo lógico de UI; el test driver puro de Fyne lo ejecuta inmediatamente en la goroutine emisora y causó una carrera del stack de ThemeOverride en la primera tanda. Se corrigió el entorno de prueba, sin sustituir fyne.Do por llamadas de UI desde workers.

La inspección Linux/Fyne/Xvfb usa datos exclusivamente sintéticos y la referencia Wellcome-Visor.png. Verifica composición, grupos, favoritos, temas y ventana compacta640×420. El tema claro permitió descubrir el icono ZIP con trazo blanco fijo: reutiliza ahora strokeResource, con clave y color dependientes del tema. No se renuevan objetivos globales de RAM/CPU ni certificación nativa Windows/macOS.

Resultados finales UI-019: suite/vet completos ci y nativos Linux/Fyne pasan; race UI/config completo pasa tras las tarjetas y race de bienvenida pasa tras el último ajuste de icono/URL. Siete tests de bienvenida pasan en Windows386/Wine11.21, incluido persistencia, comparación y rutas. Cinco ejecutables, auditoría ELF/PE, dos ZIP Unicode/noargs desde `/` seleccionados en Mi biblioteca y doce SHA-256 correctos. NATIVE8 reproduce `[0,0,20,64,143,144,236,255]` en Linux nativo y Windows386/Wine, sin emulación de CPU. Los scripts de prueba se adaptaron a la nueva posición/altura de bienvenida; se conserva la comparación de píxeles. Oscuro (captura histórica retirada), grupos (captura histórica retirada), claro (captura histórica retirada), compacto (captura histórica retirada). No se afirma ejecución nativa Windows/macOS ni nuevas mejoras medidas de rendimiento.

## Cola de trabajos · RES-001 / REQ-017,019,020,023,050

`TestWorkerCancellationReleasesQueuedReferences` reproduce la retención de closures en el array de la cola después de cancelar; falla antes del cambio y pasa al limpiar la celda vacante. Comprueba además cancelación del contexto, prioridad y orden de los supervivientes, sustitución por clave y rechazo tras cerrar. Las comprobaciones de referencias inspeccionan el almacenamiento que el GC todavía puede alcanzar, sin depender de tiempos de finalizadores. El benchmark compara sustitución prioritaria con ocho trabajos de miniaturas pendientes. [Datos antes/después y alcance](PERFORMANCE.md#cola-de-trabajos-cancelables-res-001-req-017019020023050).

Pasan suite/vet completos con `-tags ci` en el host y sin tags en Linux con dependencias Fyne. Pasan con race las regresiones de cola, rueda continua, controles/sincronización y MPR. Dos invocaciones iniciales del terminal terminaron143 antes de completar sus suites; se repitieron mediante unidad de ejecución y sólo se registra como éxito la repetición terminada con código0. No se renuevan las certificaciones pendientes de plataformas nativas ni las cifras globales de RSS.

## Presentación, presets y LUT · LUT-001–006 / REQ-047–054

30/11/2026: pasan `go test ./...` y `go vet ./...` sin tags en Linux amd64 con las dependencias gráficas Fyne. En el host pasan suite/vet con `-tags ci` y la suite completa `go test -race -tags ci ./...`. Se repitieron después de corregir la selección de menú MPR/2D, el mínimo WW dependiente de función y las etiquetas descriptivas variables entre cortes. Los resultados de cobertura anteriores de esta guía son históricos; no se atribuyen a este incremento.

- `imaging`: referencias numéricas independientes para LINEAR/LINEAR_EXACT/SIGMOID, WW=1, extremos/finitos, signo/HighBit/uint16, rescale/LUT/padding, percentiles/rango y polaridad. La caché se prueba por contenido, presupuesto y concurrencia/cancelación; el pseudocolor separa índice e inversión y mantiene padding negro.
- `dicom`: archivos Part10 reales, ventanas/VOI múltiples con nombres, descriptores US/SS implícitos y primer índice VOI negativo, MONOCHROME1/2 con Shape, padding implícito, incompatibilidad modalidad/rescale y rechazo de color no soportado. Las regresiones pydicom existentes siguen pasando. `mpr` relee derivados y conserva ventanas/VOI alternativas; etiquetas distintas no invalidan una geometría e intensidad equivalentes.
- `presets/config`: orden de catálogo, CT por modalidad, LUT256RGB válidas/malformadas/duplicadas/excesivas, recursos embebidos, esquema inválido, escrituras atómicas, fallback privado y ausencia de estado de pacientes en preferencias. `viewport` compara gris/RGBA y buffers reutilizables sin modificar originales.
- `TestDisplayControlsAndSynchronization`: CT/MR reales sintéticos del mismo paciente/estudio y otro paciente; selección de VOI y píxel esperado, HUD VOI, presets, Manual, WW=0,5 en LINEAR_EXACT, LUT/inversión/restablecimiento, sincronización optativa y exclusión por modalidad, navegación y campos de texto. Un formulario de una imagen anterior no puede cambiar la nueva. `TestMPRIntegration` verifica además el menú activo, presentación compartida MPR y aislamiento de2D.

Fuzz Linux amd64 con dos trabajadores,10s por objetivo: contraste368.555 ejecuciones en10,097s y RGB110 en11,021s; DICOM151.701 en11,069s. Tras el último ajuste se repitió DICOM:14 en11,127s, sin fallo. Esa baja exploración y la corta duración limitan el resultado; no se presenta como auditoría exhaustiva. Los seeds y regresiones deterministas pasan dentro de la suite.

Windows386/Wine11.21 pasa el lector completo y cinco regresiones UI finales: DisplayControlsAndSynchronization, MPRIntegration, ClinicalViewportAndFilmstrip, ContinuousWheelNavigation y TemporaryLibraryImport. Wine usa Xvfb/Mesa, con advertencias de DRI3; no equivale a Windows nativo. Linux386 pasa imaging/presets/config/viewport en el host y el lector en contenedor con cargador/bibliotecas32. macOS sólo compila los tests imaging amd64/arm64, sin ejecutarlos ni producir una .app.

Inspección real Linux/Fyne en Fedora45/Xvfb1440×1000, ventana1400×820 y fantoma256×256×64: selector DICOM antes de CT, Hueso2000/350 con Hot Iron en2D e Ice sincronizado en los tres planos MPR. Al alternar pestañas cambian el menú y los controles correspondientes y se conserva la presentación independiente. Presets (captura histórica retirada), 2D (captura histórica retirada), MPR (captura histórica retirada). Las capturas contienen exclusivamente datos sintéticos. Una sesión gráfica de herramienta terminada por timeout se repitió en unidad propia; no se contabiliza como fallo del visor ni como ensayo exitoso.

Cinco ejecutables finales Linux amd64/386/arm64 y Windows386/amd64 reconstruidos y auditados ELF/PE. Los dos ZIP finales se extrajeron en carpetas nuevas con espacios/Unicode, arrancaron sin argumentos desde `/` y mostraron NATIVE8 seleccionándolo desde Mi biblioteca: `[0,0,20,64,143,144,236,255]`, Linux nativo y Windows386/Wine, sin emulación de CPU. Se verificaron doce SHA-256. No se altera la evidencia pendiente de macOS/Windows nativos, USB/HDD o hardware limitado.

Benchmarks de512²/1024²/2048²/4096², tablas1/3/4bytes, actualizaciónWW/WC, una/cuatro vistas y navegación decodificada: tres repeticiones con `-benchmem`. Doce procesos aislados adicionales miden RSS máximo/CPU/tiempo del motor. [Comandos, hardware y límites](PERFORMANCE.md#motor-de-presentación-req-054), [datos Go](../evidence/benchmarks/display-go-bench.txt), [recursos](../evidence/benchmarks/display-resources.json). Se mantiene gris de un byte por defecto y RGBA opcional; no se reciclan superficies que Fyne pueda seguir leyendo. No se infieren FPS ni cumplimiento del presupuesto global del escritorio.

## Zoom MPR simple/múltiple · MPR-006 / REQ-042,014,016

El selector de dos iconos se muestra exclusivamente junto al nombre de la pestaña MPR seleccionada. `TestZoomScope` verifica escala independiente por plano, conservación al entrar en simple, adopción de escala activa al volver a múltiple, reselección sin reinicio, límites0,025–64 y preservación de referencia/pan/intensidad. La extensión de `TestMPRIntegration` usa DICOM reales y clics de botones/arrastres: comprueba ppm efectivo de cada panel, estado de iconos sin texto, conservación al alternar pestañas, aislamiento de2D, Restaurar y liberación de accesorios al cerrar. La matriz HUD/pan/reglas recibe la misma escala que el raster del plano.

Pasan suite completa y vet sin tags en el contenedor Linux con dependencias Fyne, además de suite/vet completos con `-tags ci` en el host. Pasan MPR, integración MPR y viewport/filmstrip con race focal. Windows386/Wine11.21 pasa TestMPRIntegration y TestClinicalViewportAndFilmstrip; el test ejecutable se lanzó desde internal/ui para resolver los fixtures relativos (la primera invocación desde la raíz falló por ubicación de fixture y no se cuenta como éxito).

En Fedora45/Linux amd64/Xvfb se inspeccionaron selector junto al nombre, modo simple y Ctrl+rueda sobre coronal: el HUD coronal pasó de95,42% a109,74%, manteniendo axial95,42% y sagital133,59%. Al elegir múltiple se igualó la escala física de los tres al coronal activo (los porcentajes difieren según espaciado). Simple (captura histórica retirada), múltiple (captura histórica retirada). Se recompilaron cinco binarios Linux/Windows, auditaron ELF/PE y verificaron doce SHA-256. Los dos paquetes se extrajeron en rutas Unicode, iniciaron sin argumentos desde `/` y mostraron NATIVE8 desde Mi biblioteca en Linux nativo y Windows386/Wine, sin emulación de CPU. No se renuevan cifras de rendimiento ni validaciones de Windows/macOS nativos.

## Referencias RGB MPR · MPR-005 / REQ-042

Por solicitud explícita, los dos ejes antes azules pasan a X azul RGB y Y rojo RGB, opacos y con trazo de1,5 puntos. Un recuadro verde RGB sin relleno de12×12 puntos identifica su intersección; usa el mismo mapeo de referencia y tamaño fijo en pantalla. Se oculta si queda fuera del viewport. Se adapta la comprobación existente de `TestMPRIntegration` a los tres objetos de referencia.

Pasan `go test -tags ci ./internal/ui ./internal/mpr`, `go vet -tags ci ./internal/ui` y `go test -race -tags ci ./internal/ui -run TestMPRIntegration -count=1`. En el contenedor con dependencias Fyne pasan también TestMPRIntegration y vet sin tags. En Fedora45/Linux amd64/Xvfb se abrió el fantoma3D, se activó MPR y se pulsó el plano coronal: los tres paneles mostraron ejes azul/rojo y recuadros verdes en las referencias sincronizadas. Captura actualizada (captura histórica retirada).

Cinco ejecutables Linux amd64/386/arm64 y Windows386/amd64 recompilados; auditoría ELF/PE y doce SHA-256 correctos. Los dos ZIP finales se extrajeron en rutas Unicode y se abrieron sin argumentos desde `/`; seleccionando Mi biblioteca mostraron `[0,0,20,64,143,144,236,255]` en Linux nativo y Windows386/Wine11.21, sin emulación de CPU. Esta regresión portable2D no sustituye la inspección MPR anterior. Windows y macOS nativos conservan sus pendientes.

## Refinamiento de fuentes · SRC-001–004 / REQ-043–046

Se reutilizan las regresiones previas de transferencia, píxeles, comparación, biblioteca, recientes y MPR. Los nuevos casos no sustituyen sus comprobaciones con archivos reales.

- `archive`: ZIP64 pequeño y offset de directorio superior a4GiB mediante ReaderAt disperso, campos64bits fuera de rango, locator ausente/multivolumen, nombres UTF-8/CP437, colisiones por caso/NFC/directorio y tamaño descomprimido falseado. Se conservan Zip Slip, enlaces, límites/ratio, CRC incorrecto, truncamiento y cancelación. `FuzzDirectory` añade semillas ZIP64 y CP437.
- `source`: leases simultáneos, archivo protegido durante cierre/evicción, reutilización de una construcción, presupuesto y fallback privado del SO. Cancelar después de escribir un bloque exige eliminar el parcial. Un archivo de cero bytes también permanece mientras tenga lectores. Sólo se retira la sesión propia.
- `filesystem`: `TestUnifiedSources` lee DICOM reales desde Store y Deflate, sin índice, con DICOMDIR anidado o inválido y carpeta CP437. Contrasta catálogo repetido desde metadatos, muestras, estrategias, cancelación, cierre y originales/sentinela intactos. `TestDICOMDIRRecovery` descubre un archivo sin extensión en la raíz autorizada pese a índice inválido/referencias ausentes. `TestZIPFirstImageProgress` comprueba publicación antes de terminar un ZIP pequeño.
- `TestPhysicalSeriesOrder` usa posición/orientación frente a instancia/nombre y exige fallback de la serie entera si falta geometría. `TestPreamblePolicy` registra el rechazo del dataset sin metacabezado y de firma DICM ausente; no se afirma soporte raw.
- `cache/config`: LRU de metadatos con presupuesto y copias aisladas, exclusión de LUT, preservación de DICOMDIR vacío y perfiles386. Sesión de configuración/biblioteca/exportación ante destino bloqueado y prueba POSIX de permisos de sólo lectura cuando las credenciales no los eluden. La raíz configurada y sus originales permanecen intactos.
- UI: `TestTemporaryLibraryImport` confirma desde el diálogo real una copia temporal, la encuentra en Mi biblioteca, la visualiza, evita recientes efímeros y comprueba limpieza tras los workers. `TestBoundedImmediateNeighbours` verifica ambos vecinos cuando caben y sólo el preferente bajo un presupuesto de un frame. `TestSeriesChoiceIdentityAndBounds` cubre etiquetas duplicadas/reservadas y texto excesivo sin fusionar identidades. `TestOnlyVisibleSeriesRenderers` crea1000 modelos, materializa pocas tarjetas, llega a la última con scroll y mantiene la selección.

Fuzz ejecutado en Linux amd64 con dos trabajadores durante10s por paquete: ZIP128.993 ejecuciones en11,08s y DICOM11 ejecuciones en11,13s, sin fallos. La baja cantidad de casos DICOM y la duración corta limitan esa evidencia; no se presenta como auditoría exhaustiva. Las regresiones deterministas complementan el fuzz. Las mediciones se ejecutaron aparte, sin ese trabajo concurrente. [Condiciones](PERFORMANCE.md#refinamiento-de-fuentes-req-046), [estrategias](../evidence/benchmarks/source-strategies.json), [arranque](../evidence/benchmarks/source-startup.csv), [navegación por píxeles](../evidence/benchmarks/source-navigation.json), [benchmarks Go](../evidence/benchmarks/source-go-bench.txt).

La prueba gráfica usa Xvfb privado, exige PID y nombre del ejecutable y valida los píxeles del estudio elegido. El harness se adaptó a la bienvenida centrada y a selección por teclado de Mi biblioteca para no elegir una fila incorrecta del popup largo. Las corridas ambiguas o incompletas se descartaron. Se distinguen tiempos del motor, tiempos gráficos con automatización y límites observados de RAM/latencia.

Cierre técnico: `go test ./...` y `go vet ./...` sin tags pasan en el contenedor Linux amd64 con dependencias nativas de Fyne. Pasan también suite y vet `-tags ci`, y la suite completa `-race -tags ci ./...` en el host. Después de introducir filas ligeras se repitieron suite/vet exactos, race completo y las regresiones afectadas. `TestReadOnlySessionStorage` pasó en el host sin privilegios; comprueba permisos POSIX de sólo lectura, no desconexión de un medio físico.

Doce regresiones UI finales pasan en Windows386 bajo Wine11.21: importación temporal, ambos vecinos limitados, tarjetas visibles, etiquetas/identidad, MPR, HUD/filmstrip, rueda, refresco, carpetas, biblioteca, series y arranque. Pasan también los paquetes source y archive, incluido temporal parcial cancelado, lease vacío, CP437 y ZIP64 con offset superior a4GiB. Una ejecución Wine simultánea quedó detenida; la repetición aislada y después secuencial con timeout pasó. No se atribuye una causa no demostrada ni se cuenta esa primera tanda como éxito.

Cinco ejecutables se reconstruyeron: Linux amd64/386/arm64 y Windows386/amd64. Auditoría ELF/PE y doce entradas SHA-256 verificadas. macOS: se compilaron los tests del módulo source para amd64/arm64, sin ejecutar; eso no es una build Fyne ni una aplicación distribuible. Faltan SDK/runner Apple para generar/probar sus .app, y Windows nativo continúa pendiente. Los resultados de Linux nativo y Wine se registran por separado, sin certificación clínica ni promesa de presupuestos de RSS/latencia cumplidos.

Los dos ZIP finales se extrajeron en carpetas Unicode independientes, se ejecutaron sin argumentos desde `/` y se seleccionó su estudio desde Mi biblioteca. En Fedora45 x86-64/Xvfb, Linux amd64 nativo y Windows386 bajo Wine11.21 mostraron los ocho grises exactos `[0,0,20,64,143,144,236,255]`. No hubo emulación de CPU. Se comprobó la copia empaquetada, no sólo el binario del directorio de compilación. Las capturas locales de esta ejecución se guardaron en `/var/tmp/source-packages-final/`.

## Preparación

Usar el entorno de compilación de BUILD.md. Para pruebas sin ventana del sistema se puede ejecutar `go test -tags ci ./...`. Para probar el binario gráfico se utiliza el driver desktop con CGO y un servidor gráfico.

```sh
go fmt ./...
go vet ./...
xvfb-run -a go test ./...
xvfb-run -a go test -race ./...
xvfb-run -a make coverage
make fuzz profile
go run golang.org/x/vuln/cmd/govulncheck@v1.10.0 ./...
```

## Evidencia por capa

| Capa | Pruebas y criterio |
|---|---|
| DICOM e intensidad, REQ-012–015 | `TestPydicomReference` compara cada muestra original y gris mostrado con pydicom. `TestModalityVOIPydicom` lee secuencias LUT reales. Pruebas de signo, windowing, inversión, padding, orientación y calibración por eje. |
| Geometría y caché, REQ-011,015,017 | Transformación directa e inversa, proporciones, ángulos y longitud. La LRU desaloja por bytes. Dos visores de un mismo objeto comparten la referencia al original. |
| Descubrimiento y portabilidad, REQ-006–008,027–028 | Rutas Unicode, sin extensión, enlaces, fechas/UID, XDG personalizados, traslado del directorio completo, preferencias inválidas y biblioteca de sólo lectura. Apertura externa sin incorporación. |
| Interfaz, REQ-009–011,036–038 | Testing de Fyne. Tema, nueve herramientas, atajos, filtro, categorías, tamaño, estado de los visores, distancias y exportación. Cien cambios de layout y cien aperturas/cierres de un estudio con decodificación real. La prueba de interacción despacha los callbacks en un hilo lógico de eventos. |
| Transferencia, REQ-029–035 | Copia desde carpeta y ZIP, File-set completo y parcial, CRC, conservación byte por byte, archivo de sólo copia, tres niveles ZIP, cancelación, UID conflictivo, importación incremental, destino existente y desaparición del origen. |
| Robustez, REQ-031,040 | Conteos y tamaños del ZIP, corrupción, rutas absolutas, colisiones, symlinks, límites, mutación con fuzz de directorio y DICOM. Se vuelve a leer el flujo de salida antes de publicarlo. |

La regeneración de fixtures mediante `scripts/fixtures/generate-fixtures.py` utiliza pydicom y NumPy sólo durante el desarrollo. Las muestras versionadas son sintéticas. Además se probó el CR público de TCIA distribuido como testdata/4.dcm por suyashkumar/dicom v1.1.0, configurando DICOM_PUBLIC_CR con su ubicación local. La prueba comprobó 1760 × 2140, 10 bits almacenados y ancho de ventana 1023.

## Pruebas integradas opcionales

Después de compilar, elegir nombres de salida nuevos. Los directorios existentes se conservan.

```sh
tmp=$(mktemp -d)
DICOM_VIEWER_BINARY="$PWD/dist/linux-amd64/dicom-viewer" \
DICOM_VALIDATE_FILESET="$tmp/fileset" DICOM_VALIDATE_PACKAGE="$tmp/paquete.zip" \
go test -count=1 ./internal/infra/transfer
python3 scripts/qa/check-fileset.py "$tmp/fileset"
unzip -t "$tmp/paquete.zip"
DICOM_TEST_DISTRIBUTION="$PWD/dist" go test ./internal/infra/transfer -run TestLocalPlatformPackages -count=1
xvfb-run -a bash scripts/qa/smoke.sh "$PWD/dist/linux-amd64/dicom-viewer" "$PWD/testdata/dicom/NATIVE16"
```

pydicom FileSet recorrió paciente, estudio, serie y dos instancias, resolvió las referencias relativas dentro de la carpeta y confirmó ambos SHA-256. DCMTK abrió un original exportado como Computed Radiography Image Storage. Para simular espacio insuficiente, TestFullVolume recibe DICOM_TEST_SMALL_VOLUME con un tmpfs de 1 MiB y DICOM_TEST_LARGE_IMAGE con un fantoma de 18 MB. Para la matriz de paquetes se necesitan cinco binarios locales.

Las pruebas manuales pendientes de plataformas, medios y hardware se registran en el tablero. La evidencia clínica queda fuera de esta suite.

## Resultado de la ejecución local

La suite completa pasó en Linux amd64, incluida la prueba de interfaz que importa una carpeta, abre su copia y exporta una selección entre dos estudios de distinto origen. El detector de carreras se ejecutó con el driver de pruebas y los trabajos de render y escaneo activos. El perfil conjunto instrumentó los paquetes del proyecto con `-coverpkg=./...`, para contar también el código ejercitado por las pruebas de integración. Con las cinco distribuciones locales disponibles y la muestra pública se cubrió el **81,1 %** de las sentencias. En las pruebas específicas de intensidad se cubrió el **98,3 %** y en mediciones el **100 %**.

El caso de volumen lleno pasó en un tmpfs de 1 MiB. Al cambiar entre dos letras asignadas al mismo volumen sintético en Wine, ambos ejecutables de prueba Windows resolvieron de nuevo la ruta relativa bajo la segunda letra. La compilación de los adaptadores de datos y plataforma para macOS con CGO desactivado se verifica por separado de la aplicación gráfica. La propia Fyne necesita el SDK y CGO para esta última.

Tras actualizar x/image y x/text, govulncheck v1.10.0 comunicó cero hallazgos alcanzables. También enumeró 10 hallazgos en paquetes importados y 11 en módulos requeridos sin ruta de llamada detectada. La base de vulnerabilidades cambia. El fuzz con las dos cabeceras sintéticas nuevas completó 64.046 entradas DICOM en 16 s. El de directorios ZIP completó 130.638 en 13 s.

Las regresiones `TestRefreshReplacedOriginal` y `TestSourceReplacement` comprueban el reemplazo del contenido con la misma ruta y los mismos UID. Se probaron el refresco de las vistas local y externa, la detección de un miembro ZIP cambiado con fecha externa conservada y el rechazo de confirmar una copia, exportación o eliminación sobre una selección obsoleta. La prueba de identidad comparte un original mayor que la caché configurada.

En Wine 11.21 se ejecutó la suite de los paquetes internos con binarios de pruebas de Windows 386 y amd64. Incluyó la eliminación confirmada de copias importadas y la actualización al reemplazar un original, tras corregir el nombre provisional en 32 bits.

Para generar el ejemplo x86 en Linux, indicar `DICOM_VIEWER_TARGET=windows/386`, la ruta del PE32 en `DICOM_VIEWER_BINARY` y un ZIP nuevo en `DICOM_VALIDATE_PACKAGE`, y ejecutar `go test -count=1 -run '^TestPortablePackage$' ./internal/infra/transfer`. La prueba del volumen mapeado acepta una carpeta temporal en `DICOM_TEST_MAPPED_PATH`.

La suite opcional de FAT32 ejercita los mismos métodos de importación y exportación en el controlador de Linux. Incluye ENOSPC posterior al primer objeto, EFBIG, cambio de montaje, lectura tras el traslado y retirada USB virtual. Se comprobaron los códigos de error de Windows en Wine x86 y x64. [Condiciones, comandos y resultados](../evidence/2026-11-29-fat32.md).

La prueba gráfica del paquete arranca el ejecutable sin argumentos desde otro directorio y selecciona NATIVE8 en Mi biblioteca. El comparador inspecciona la captura a escala original y contrasta sus ocho niveles RGB con la referencia. Se comprobó que rechaza un visor vacío, una captura con sólo la miniatura y una imagen con un nivel alterado. En ARM64 la prueba deja tiempo al decodificador emulado entre intentos de selección. [Prueba de escritorio](../../scripts/qa/smoke-library.sh) · [Comparador](../../scripts/qa/check-library-frame.py).

## Inicio y recientes

TestWelcomeMoreAndActionLayout comprueba la expansión de cinco accesos a la lista completa, el filtro de favoritos, Ver más (N) junto a Vaciar recientes, su desaparición al expandir o quedar cinco o menos accesos y las aperturas debajo. También comprueba la retirada de Abrir estudio y Listo.

`TestStandaloneLauncher` comprueba que el arranque sólo crea la bienvenida, con biblioteca sin escanear y visores y caché pendientes de construir. Prueba las transiciones por apertura de archivo y por un reciente, con una sola ventana de aplicación. `TestLauncherCloseSavesRecents` verifica el guardado de alias y favoritos al cerrar desde la bienvenida sin cambiar el tamaño recordado del visor.

La bienvenida flotante y REQ-041 se comprueban con `TestHomeRecentsAndFavorites`, `TestRecentRelocation` y `TestRecentLimitAndInvalidFile`. La prueba de interfaz abre originales DICOM reales, una carpeta y un ZIP, cambia un alias, marca un favorito, reabre el reciente y verifica la configuración tras cerrar. Contrasta la extensión y el orden de fechas, conserva el favorito al vaciar recientes y comprueba que una apertura fallida conserva el historial. También comprueba los bytes del original. Las pruebas de configuración trasladan la carpeta portable y verifican el límite de accesos y un JSON inválido. La prueba de interfaz cierra el panel recuperado desde el visor al pulsar fuera y vuelve a la bienvenida tras cancelar el selector. También se comprueba el centrado del estado vacío y la ausencia de Continuar al visor. TestActivityReplacementAndCancel comprueba que una finalización antigua conserva el indicador de su sustituta y que terminar o cancelar detiene los indicadores.

## Navegación por carpetas y comparación

Para REQ-004, REQ-007, REQ-011, REQ-014, REQ-028 y REQ-036, `TestFolderNavigationAndLayouts` recorre dos niveles del selector Fyne, vuelve al padre, abre una imagen externa y prueba las dos acciones de **Ver → Comparar carpetas** en Mi biblioteca. Comprueba el origen de cada imagen decodificada, una carpeta interna de ZIP, el límite de navegación del visor y el recuadro vacío en la distribución de tres imágenes. `TestHiddenReferences` cubre DICOMDIR y ZIP con referencias a archivos ocultos, incluido un directorio con atributo DOS cuyo registro aparece después de su contenido. `TestWindowsHiddenEntries` establece el atributo oculto en un archivo y un directorio de Windows y comprueba ambos modos del selector y el escaneo recursivo. Pasó en Wine x86.

En Fedora 45 x86-64, con Xvfb de 1024 × 768 y el ejecutable Linux nativo, las dos acciones del menú Layout se probaron sobre una biblioteca sintética. En las dos capturas se contrastaron los ocho grises de cada visor con NATIVE8 y NATIVE16 de `testdata/dicom/expected.json`. Dos subcarpetas (captura histórica retirada) · Una carpeta (captura histórica retirada).

Estos comandos recrean el ejemplo de comparación en un directorio temporal a partir del visor compilado para Linux x64.

```sh
ejemplo=$(mktemp -d)
mkdir -p "$ejemplo/studies/Serie A" "$ejemplo/studies/Serie B"
cp dist/linux-amd64/dicom-viewer "$ejemplo/DICOMViewer"
cp testdata/dicom/NATIVE8 "$ejemplo/studies/Serie A/Imagen 01"
cp testdata/dicom/NATIVE16 "$ejemplo/studies/Serie A/Imagen 02"
cp testdata/dicom/NATIVE16 "$ejemplo/studies/Serie B/Imagen 01"
(cd / && "$ejemplo/DICOMViewer")
```

En **Ver → Comparar carpetas → Elegir carpeta para comparar…**, elija **studies** y vuelva al submenú para seleccionar **Comparar subcarpetas**. Repita la elección con **Serie A** y ejecute **Comparar imágenes de la carpeta**. Los encabezados de los recuadros identifican la carpeta y el archivo de cada imagen.

## Cabeceras y comparación independiente de píxeles

`TestFileMetadataWindow` contrasta los metadatos de ambas radiografías sintéticas con el recorrido completo del adaptador, verifica todos sus píxeles y rechaza archivos truncados antes y después del encabezado de Pixel Data. `TestZIPMetadataWindows` descubre, exporta, abre y reimporta ambos objetos desde un ZIP comprimido, comprobando los hashes de los archivos completos. El generador de fixtures utiliza pydicom. [Archivos sintéticos](../../testdata/metadata).

La prueba opcional de la CR pública comprueba también los hashes nativo y de pantalla. La referencia de pantalla se obtiene con pydicom y NumPy usando los atributos del fixture (10 bits sin signo, pendiente 1, intercepto 0 y MONOCHROME1). El cálculo reproduce la ventana de la imagen y el redondeo de los grises de 8 bits.

```sh
go mod download github.com/suyashkumar/dicom@v1.1.0
export DICOM_PUBLIC_CR="$(go env GOMODCACHE)/github.com/suyashkumar/dicom@v1.1.0/testdata/4.dcm"
go test -count=1 -run 'TestPublicRadiograph|TestFileMetadataWindow|TestZIPMetadataWindows' ./internal/domain/dicom ./internal/infra/dicomfile ./internal/infra/transfer
python3 - "$DICOM_PUBLIC_CR" <<'PY'
import hashlib, sys
import numpy as np
from pydicom import dcmread
from pydicom.pixel_data_handlers.util import apply_modality_lut, apply_voi_lut
ds = dcmread(sys.argv[1])
values = apply_voi_lut(apply_modality_lut(ds.pixel_array, ds), ds)
gray = np.floor(255 * (1 - values / 1023) + 0.5).astype("uint8")
print(hashlib.sha256(ds.PixelData).hexdigest(), hashlib.sha256(gray.tobytes()).hexdigest())
PY
```

### Mediciones y anotaciones editables (UI-011)

REQ-010, REQ-014–016 y REQ-041. `go test -tags ci ./internal/ui -run 'TestMeasurementMouseAndTextEditing|TestAnnotationsAndViewActions|TestHomeRecentsAndFavorites' -count=1` entra por el botón Mediciones y su menú, reproduce MouseDown/MouseUp/DoubleTapped con dos clics rápidos, completa un ángulo y arrastra una flecha. Crea texto, cambia color y fondo, conserva el foco de entrada frente al tap diferido, rota/redimensiona y verifica el marco de un punto y su área de edición. Edita y elimina sólo ese texto, conserva las medidas y compara los bytes originales de píxeles. Comprueba Modo ventana tanto en la barra como en el menú y el orden estrella/lápiz de recientes con iconos de estado y botones sin fondo.

En Fedora 45 x86-64, el mismo caso falla al usar por overlay el manejo anterior de clics: `quick clicks lost the measurement or expanded the viewport []`. Pasa con el manejo corregido. La suite con race y vet pasó en Linux amd64. Las tres regresiones también pasaron con el ejecutable de pruebas Windows x86 bajo Wine, ejecutado desde `internal/ui` para resolver las muestras sintéticas. La ventana Linux nativa en Xvfb mostró la distancia calibrada tras dos clics rápidos.

Los cinco binarios locales y ambos ZIP se regeneraron para UI-011. En Linux x64 nativo y Windows x86 mediante Wine, `scripts/qa/smoke-library.sh` inició el paquete extraído sin argumentos, entró desde la bienvenida y seleccionó NATIVE8 desde Mi biblioteca: `[0, 0, 20, 64, 143, 144, 236, 255]`. Se comprobaron las doce entradas de `dist/SHA256SUMS.txt` y las dependencias PE/ELF. En la ventana Linux se verificaron el foco de escritura, texto cian en marco fino, orden estrella/lápiz a la derecha y favorito amarillo con contorno negro.

### Modal de acceso reciente (UI-012)

REQ-005/009/036/041. `TestHomeRecentsAndFavorites` conserva la prueba con originales DICOM y ZIP reales y añade alias inválido (Guardar deshabilitado), corrección válida, X que descarta sin cerrar Inicio y Quitar que elimina sólo el acceso conservando el ZIP. Pasó en Linux amd64 y con el ejecutable Windows x86 bajo Wine, junto a `TestLauncherCloseSavesRecents`. Pasaron la suite Go y `go vet -tags ci ./...`.

En Fedora 45 x86-64/Xvfb se inspeccionó el diálogo nativo con Origen Carpeta · DICOM: tarjeta oscura redondeada, dos columnas, X superior, botones a la derecha, check tras Guardar y ausencia de Cancelar. Muestreo de captura: fondo `[30,30,30]`, azul `[37,99,235]`, hover azul `[32,87,206]` y hover rojo tenue `[47,33,33]`. Se actualizaron cinco binarios y ambos ZIP, con dependencias auditadas y doce SHA-256 correctos. Los paquetes Linux x64 nativo y Windows x86 (Wine) iniciados sin argumentos y seleccionados desde Mi biblioteca mostraron `[0,0,20,64,143,144,236,255]` para NATIVE8.

### Bienvenida compacta (UI-013)

REQ-005/009/017/036/041. TestWelcomeMoreAndActionLayout verifica cinco accesos iniciales, Ver más (2) para siete válidos, exclusión de index, expansión con desaparición del chip, filtro por clic y tecla espacio, botón ausente con cinco o cero accesos y reajuste de Vaciar recientes sin hueco. Comprueba tres columnas iguales separadas 10. TestHomeRecentsAndFavorites sigue abriendo DICOM, carpeta y ZIP reales, editando alias, marcando favorito y comprobando originales. Pasaron suite Go, vet y race UI en Linux amd64; las regresiones de bienvenida/recientes/actividad pasaron en Windows x86 mediante Wine.

En Fedora 45 x86-64 con Xvfb, sin emulación de CPU, se inspeccionaron filas, hover completo, toggle en ambos estados, contador, lista ampliada y editor. Captura: fondo `[24,24,24]`, hover `[36,36,36]`, favorito `[250,204,21]`, ZIP `[37,99,235]` y carpeta `[58,58,58]`. Se actualizaron cinco binarios y ambos ZIP y se verificaron dependencias y doce SHA-256. Los paquetes Linux x64 nativo y Windows x86/Wine extraídos en rutas Unicode y abiertos sin argumentos mostraron `[0,0,20,64,143,144,236,255]` al seleccionar NATIVE8 desde Mi biblioteca.

### Escritorio carbón (UI-014)

REQ-005/009–011/013–016/036. Pasaron suite Go, vet y race UI en Linux amd64. TestDesktop verifica el ancho inicial de 260–280, los 100 ciclos de distribución, plegado, recuperación y estado activo por atajo. TestMeasurementMouseAndTextEditing abre el popup desde la nueva cápsula y conserva clics rápidos, texto editable, colores, borrado y Modo ventana. Esas regresiones, anotaciones, carpetas/layout y bienvenida pasaron en Windows x86 mediante Wine.

En Fedora 45 x86-64/Xvfb se inspeccionó la ventana nativa de 960×640: menú `[20,20,20]`, barra `[26,26,26]`, lateral `[22,22,22]`, viewport `[0,0,0]` y Abrir `[37,99,235]`. Los nueve controles caben en una fila; el lateral mide inicialmente 270, las miniaturas son 40×40 y el HUD conserva las direcciones reales. Se comprobó el estado activo al pulsar Z. Se mantiene el modo automático/claro; Wine usó el claro de su sistema.

Cinco binarios y ambos ZIP actualizados; dependencias y doce SHA-256 correctos. Los paquetes Linux x64 y Windows x86/Wine, extraídos limpios en rutas Unicode y ejecutados sin argumentos desde otro directorio, mostraron `[0,0,20,64,143,144,236,255]` al seleccionar NATIVE8 desde Mi biblioteca. El script recorre studies, DICOM e imagen, y reenfoca/espera al selector tras la bienvenida para admitir el arranque más lento de Wine. Se validó la sintaxis de los scripts de escritorio y de las nuevas coordenadas del benchmark; las cifras estadísticas anteriores de rendimiento no se han vuelto a medir para este diseño.

### Explorador visual de series (UI-015)

REQ-007/009/011/014/017/028/030/036. `TestSeriesMetadataGrouping` comprueba identidades por origen, paciente/emisor, estudio y serie, UID ausente, orden de instancias, recuento de frames opacos y fecha española. Un paciente sin emisor se acota además por nombre normalizado y origen; puede tener varios estudios sin fusionar sus series. `TestVisualSeriesSidebar` usa 13 archivos DICOM reales para formar 12 series: bloquea el worker de imágenes mientras opera los filtros, comprueba que sólo se solicitan miniaturas visibles, cancela las ocultas, desplaza el scroll y carga la nueva miniatura. Prueba recuentos íntegros, selección del viewport activo, navegación que termina en el límite de la serie e invalidación de píxeles y miniaturas al cambiar el original.

`TestFolderNavigationAndLayouts` abre el nuevo diálogo Elegir carpeta para comparar… y mantiene las regresiones de subcarpetas, ZIP y asignación manual posterior. Se retiró la prueba de ramas del widget.Tree por la sustitución explícita solicitada; se conservan las comprobaciones de jerarquía física para comparar carpetas. La suite completa `go test -tags ci ./...`, `go vet -tags ci ./...` y `go test -race -tags ci ./internal/ui ./internal/dicom` pasan en Linux amd64. Las regresiones de series, carpetas, biblioteca y arranque pasan con el ejecutable de pruebas Windows x86 en Wine.

En Fedora 45 x86-64/Xvfb, sin emulación de CPU, se inspeccionó el lateral nativo: fondo #141414, dos selectores y búsqueda fijos, fecha 29 jul 2026, tarjetas de 180×180, cantidades 2 y 1, borde azul seleccionado, etiqueta blanca activa/gris inactiva y pestaña de plegado. Captura de dos series sintéticas (captura histórica retirada). La carga usa el worker existente y `fyne.Do`; caché de 32 miniaturas (menos de 4 MiB de píxeles), máximo ocho trabajos pendientes, liberación de imágenes de tarjetas fuera de vista, cancelación/versionado y registro de fallos para evitar reintentos continuos. Abrir o Actualizar biblioteca permite reintentar; Bajo consumo evita solicitar miniaturas adicionales. Esto no amplía el soporte de decodificación multiframe.

Se reconstruyeron Linux amd64/386/arm64 y Windows 386/amd64 y los dos ZIP de muestra. Ambos se extrajeron limpios en rutas Unicode, se iniciaron sin argumentos desde otro directorio y se seleccionó su tarjeta en Mi biblioteca: Linux amd64 nativo y Windows x86 bajo Wine confirmaron `[0,0,20,64,143,144,236,255]`. Dependencias y doce entradas SHA-256 verificadas. Windows y macOS nativos siguen pendientes en TASK-014. Los scripts de smoke seleccionan ahora la tarjeta; se validó la sintaxis del benchmark con las nuevas coordenadas de búsqueda/selección, sin repetir sus mediciones estadísticas. El harness de estrés de selección por filas requiere adaptación a series antes de repetir sus cifras.

### Refresco conservando zoom (UI-016)

REQ-011/013/014/017/028. `TestLibraryDialogs` conserva el encuadre aplicado mediante gestos al navegar con la rueda de NATIVE8 a NATIVE16 y comprueba que cambian los píxeles. `TestRefreshReplacedOriginal` reemplaza bytes reales del archivo compartido por dos visores con distintos zooms/posiciones/transformaciones: ambos reciben el nuevo original compartido y mantienen su geometría independiente. Comprueba también que volver a seleccionar redibuja, Restaurar sólo reinicia el visor elegido y cerrar/cargar una vista vacía recupera el ajuste inicial. Ambas regresiones fallaron con el código previo, que llamaba a restore desde showItem.

Pasan la suite completa `go test -tags ci ./...`, `go vet -tags ci ./...` y las cuatro regresiones de refresco, biblioteca, series y carpetas con `go test -race -tags ci ./internal/ui -run 'TestRefreshReplacedOriginal|TestLibraryDialogs|TestVisualSeriesSidebar|TestFolderNavigationAndLayouts' -count=1`. Las cuatro pasan también con el ejecutable Windows x86 bajo Wine en Fedora45 x86-64. El render conserva el trabajo asíncrono y la invalidación de versión; no se introduce polling ni modificación de originales.

Cinco binarios y ambos ZIP reconstruidos; dependencias auditadas y doce SHA-256 correctos. En Fedora45/Xvfb, los paquetes extraídos limpios en rutas Unicode, abiertos sin argumentos desde otro directorio y seleccionados desde Mi biblioteca, muestran los ocho grises `[0,0,20,64,143,144,236,255]`: Linux amd64 nativo y Windows x86 mediante Wine. Windows/macOS nativos siguen pendientes; esta prueba no certifica esas plataformas.

### Recorrido continuo sólo con rueda (UI-017)

REQ-011/013–017/019/028. El usuario descarta Play y reproducción automática. `TestContinuousWheelNavigation` carga originales NATIVE8/NATIVE16 locales, aplica zoom, pan, ventana manual e inversión y bloquea el worker para simular lectura lenta. Envía 41 movimientos de rueda y comprueba que nunca se retira el frame visible, no cambian los ajustes y el historial conserva exactamente los accesos/fechas previos. Al desbloquear sólo publica el último destino completo. Al faltar el siguiente archivo elimina la presentación anterior y muestra el error; cerrar libera frames. El mismo ensayo en Bajo consumo confirma que no se prepara un corte adicional.

`TestVisualSeriesSidebar` comprueba además la preparación del vecino siguiente y que la LRU no supera su presupuesto. La preparación usa el worker existente y un único trabajo por visor, se cancela al navegar/cerrar/refrescar y valida versión, generación y la identidad de la caché antes de publicar. No asigna buffers adicionales fuera de la LRU para guardar vecinos ni interpola imágenes médicas. La comparación por carpetas conserva su recorrido y no hace precarga adicional.

Pasan suite Go completa y vet, y las cinco regresiones de rueda/series/refresco/biblioteca/carpetas con race en Linux amd64. Las mismas cinco pasan en Windows x86 bajo Wine sobre Fedora45 x86-64. No se midió FPS ni se repitió el benchmark de arranque: estas pruebas verifican continuidad durante carga y publicación correcta, no garantizan una cadencia independiente del disco, tamaño de imágenes o hardware.

Cinco binarios y dos ZIP actualizados; dependencias PE/ELF auditadas y doce SHA-256 verificados. En Fedora45/Xvfb se extrajeron los dos paquetes en rutas Unicode, se iniciaron sin argumentos desde otro directorio y se eligió el estudio en Mi biblioteca: Linux amd64 nativo y Windows x86 bajo Wine muestran `[0,0,20,64,143,144,236,255]`. Windows y macOS nativos mantienen sus pruebas pendientes.

### HUD de cuatro esquinas y tira de cortes (UI-018)

REQ-005/009–017/020/028/030/036/038. `TestClinicalHUDGeometry` comprueba las cuatro anclas a 1100×800, 600×480, 260×190 y 180×100, con zoom, escala original, rotación y píxeles no cuadrados. Las reglas sólo ocupan los huecos entre bloques, adaptan su longitud y no aparecen para espaciado en píxeles sin unidad física. Se prueban fechas/edad/plano reales y ausencia de HU cuando no se declara la unidad. `TestPydicomReference` verifica ahora también ValueAt contra los valores de modalidad independientes, tanto con muestras de8bits como de12bits con signo almacenadas en16bits.

`TestClinicalViewportAndFilmstrip` genera nueve DICOM nativos con Pixel Data de referencia intacto, dos pacientes y nuevos atributos clínicos. Comprueba su lectura real, la prioridad de ImageOrientationPatient, Frame/Location, valor390HU bajo cursor tras rotación/zoom y conservación del valor con el cursor quieto al usar la rueda. Comprueba ocho cortes, clics, scroll de la tira, desplazamiento al activo, liberación de miniaturas fuera de vista y carga asíncrona. Dos pestañas conservan su último corte; el botón × visible cierra únicamente el paciente elegido, conserva nueve originales y evita que una lectura atrasada lo reabra. Abrir explícitamente vuelve a descubrirlo. No hay barra inferior; los mensajes/actividad están arriba.

Pasan suite Go completa y vet en Linux amd64. La suite UI/DICOM/imaging con race pasó antes del último ajuste de cursor/cierre; las regresiones clínicas/rueda/series/refresco con race pasan también después de ese ajuste. Se conservan las pruebas de comparación, refresco e inmutabilidad de originales.

En Fedora45 x86-64/Xvfb se inspeccionó el ejecutable Linux nativo con una serie sintética de512×512 y nueve cortes: cuatro esquinas, orientación A/R/L real, reglas de10/20cm, lectura bajo cursor tras dos movimientos de rueda, frame3 y localización9mm, borde azul del tercer corte y × visible. Captura nativa (captura histórica retirada). No se usó emulación de CPU. Las regresiones clínicas, rueda continua, refresco, comparación, biblioteca, series y arranque pasan también en Windows x86 bajo Wine; no equivale a Windows nativo.

La regresión clínica también incorpora seis cortes mediante un segundo escaneo real y verifica que Frame pasa de1/2 a1/8 conservando el mismo original ya decodificado. Actualizar el total no requiere volver a cargar la imagen. Se reserva ancho para el valor de píxel sin relayout de reglas en cada movimiento del cursor.

Entrega final UI-018: cinco ejecutables Linux/Windows, dos ZIP y doce SHA-256 verificados, con auditoría de dependencias correcta. Ambos ZIP extraídos limpios en rutas Unicode se abrieron sin argumentos desde otro directorio y se eligió NATIVE8 desde Mi biblioteca: Linux amd64 nativo y Windows x86/Wine mostraron `[0,0,20,64,143,144,236,255]`. Windows/macOS nativos y las mediciones de FPS/arranque permanecen pendientes.

### MPR ortogonal (MPR-001–004, REQ-042)

`internal/mpr` usa un fantoma LPS4×3×5 con oráculo independiente `-100+x+10y+100z`, origen no nulo y espaciado anisotrópico. `TestOrthogonalResampling` verifica los tres planos de entrada, cuatro combinaciones de signos por plano, orden de archivos invertido, cada muestra de cada reconstrucción, dimensiones/posición/orientación/espaciado y ventana/inversión. `TestRotatedInput` gira físicamente los datos90° y comprueba que el volumen LPS coincide para las tres adquisiciones. `TestThicknessAndSliceSpacing` distingue grosor nominal de separación entre centros.

`TestGeometryRejections` cubre geometría/FOR/PixelSpacing ausentes, UID duplicados, separación irregular, gantry tilt, deriva lateral, oblicuidad, transformación/modalidad heterogénea, presupuesto y cancelación. `TestDerivedLUTsAndUnsignedPixels` escribe y relee DICOM reales con signed16 y unsigned8, LUT de modalidad/VOI/presentación y descriptor con primer índice negativo; compara muestras y tablas de pantalla manuales/automáticas e invertidas. `TestSharedPresentation` contrasta escala física, pan y proyección por plano.

`TestDerivedCache` relee las dos series guardadas y verifica UID nuevos, mismo FrameOfReferenceUID, tipo/descripcion, geometría, rescale y muestras. Comprueba reutilización sin decodificar fuentes y UID estables; corrupción de volumen o manifiesto obliga a reconstruir. Una nueva versión cambia la clave. Cancelar durante reconstrucción no publica salida ni deja staging. Cobertura observada del paquete MPR:79,2% de sentencias (`go test ./internal/mpr -cover`).

`TestMPRIntegration` abre cuatro archivos nativos reales con geometría, activa la décima cápsula y verifica pestaña dedicada, tres imágenes/HUD/referencias, ausencia de filmstrip y borde activo. Contrasta scroll, clic cruzado, zoom/pan/W-L/inversión y preservación exacta de la imagen/registro/presentación/herramienta2D al alternar. Cerrar cancela y libera; reabrir usa caché. Cambiar mtime de una fuente y volver a escanear cierra la reconstrucción obsoleta. Cerrar una construcción en cola impide su publicación atrasada. Los originales siguen presentes.

Pasaron **`go test ./...` y `go vet ./...` sin tags** en el contenedor Linux amd64 con dependencias nativas de Fyne, además de la suite y vet con `-tags ci` en el host. Pasaron MPR/UI con `-race`; después del ajuste visual de ancho del progreso volvió a pasar `TestMPRIntegration` con race, la suite exacta y vet. Las ocho regresiones MPR, viewport/filmstrip clínico, rueda continua, refresco, comparación por carpetas, biblioteca, series y arranque pasaron con el ejecutable Windows386 bajo Wine en Fedora45 x86-64. No se interpreta Wine como Windows nativo.

En Fedora45 x86-64/Xvfb, sin emulación de CPU, se inspeccionó el binario Linux con un fantoma artificial256×256×64, espaciados0,5/0,7/1,2mm. Se verificaron pestaña2D y MPR separadas, AXIAL/CORONAL/SAGITAL, regla física, HUD/orientación, clic/rueda sobre coronal y zoom compartido con Ctrl+rueda. La escala física común produce porcentajes diferentes en sagital por su PixelSpacing. Se comprobó el indicador de validación de caché con texto legible/ancho300. Captura final (captura histórica retirada). El ejemplo local Linux (`dist/examples/MPR-ortogonal/DICOMViewer`, artefacto local no incluido en Git) conserva ese fantoma sintético; no representa datos clínicos.

Se reconstruyeron Linux amd64/386/arm64 y Windows386/amd64; dependencias PE/ELF auditadas y doce SHA-256 correctos. Los dos ZIP convencionales finales se extrajeron limpios en rutas Unicode y se abrieron sin argumentos desde otro directorio. Seleccionando NATIVE8 desde Mi biblioteca, Linux amd64 nativo y Windows386/Wine mostraron `[0,0,20,64,143,144,236,255]`. NATIVE8 es una imagen única: esta prueba cubre la regresión portable2D; la reconstrucción se ensaya por separado con las pilas3D. Windows/macOS nativos, validador externo de IOD y nuevas cifras de FPS/RSS/arranque quedan pendientes; no se amplía la evidencia previa de rendimiento.
