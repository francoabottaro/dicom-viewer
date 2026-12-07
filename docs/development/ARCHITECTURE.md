# Arquitectura

El ejecutable abre una ventana Fyne y resuelve la configuración a partir de su propia ubicación. La ventana publica operaciones de catálogo y de renderizado en dos trabajadores. En modo de bajo consumo las operaciones de catálogo y renderizado comparten un trabajador activo. La comunicación de los resultados hacia Fyne usa su cola de eventos. Los cambios sucesivos de un mismo visor cancelan la solicitud anterior.

## Capas de `internal/` · MAINT-007 / REQ-021

| Capa | Responsabilidad | Dependencias internas |
|---|---|---|
| `shared/` | Diccionarios ES/EN, temporizadores de ayuda y adaptador de prefijo acotado para lectores secuenciales. | Ninguna. |
| `domain/` | Decodificación DICOM sobre lectores, presentación e intensidad, geometría y volumen MPR, mediciones, presets y raster de viewport. | `domain` y `shared`. |
| `infra/` | Archivos DICOM, biblioteca, ZIP, fuentes, configuración, persistencia MPR, LUT de usuario, transferencias y acceso al sistema operativo. | `infra`, `domain` y `shared`. |
| `app/` | Catálogo y originales compartidos de sesión, cola cancelable, precarga y preparación de operaciones de biblioteca. | `app`, `infra`, `domain` y `shared`. |
| `ui/` | Ventanas, eventos y publicación de resultados en Fyne. | Las capas anteriores y los componentes de UI indicados abajo. |

La apertura de archivos regulares vive en `infra/dicomfile`. El lector de dominio consume `io.ReaderAt` y la decodificación de una pila MPR recibe un callback por corte. El generador de UID del volumen recibe la fuente aleatoria desde `infra/cache/mprcache`. Este adaptador guarda y valida el manifiesto, el volumen y los derivados, con sus rutas y versiones de caché. `infra/config` lee los archivos LUT. El catálogo y la validación de su contenido están en `domain/presets`. El adaptador acotado de prefijo es compartido por ZIP y datasets Deflate, con el mismo límite y error.

`app/worker` conserva cancelación por clave, prioridad, limpieza, precarga acotada y la identidad comparable de una solicitud de render. La UI sigue suministrando los callbacks que publican en el hilo de Fyne. `app/session.Images` posee los leases de originales y la LRU por bytes. Reset cambia de generación sin invalidar referencias activas. Las transferencias de `app/library` seleccionan la ubicación y el alcance antes de delegar E/S a `infra/transfer`.

## Flujos de interfaz

| Paquete | Responsabilidad |
|---|---|
| `ui/ui.go` | Decide entre Bienvenida sin argumentos e Inicio con rutas y administra el ciclo de vida de la ventana. |
| `ui/shared/` | Tema, componentes, textos de presentación comunes y selector de archivos y carpetas. |
| `ui/welcome/` | Lanzador, pantalla compartida, búsqueda y filtros de recientes. `adapter.go` declara los callbacks hacia el dueño de la ventana. |
| `ui/welcome/recents` | Inspector, miniaturas, edición, iconos, accesos y selección de elementos para comparar. |
| `ui/welcome/patient` | Formato de identidad, coincidencias de pacientes y edad documentada al estudio. |
| `ui/home/shell` | Composición de la ventana, pestañas, layouts, catálogos, menús, ayuda y cruces entre vistas. `start_panel.go` presenta la misma Bienvenida en Archivo → Inicio. |
| `ui/home/browser` | Explorador de series y tarjetas virtualizadas. |
| `ui/home/viewer2d` | Filmstrip y controles de presentación. `pane` posee visor, entrada y publicación de imágenes. `marks` dibuja anotaciones. `hud` presenta metadatos para 2D y MPR. |
| `ui/home/mpr` | Pestañas, paneles, zoom, referencias y proyección ortogonal. |
| `ui/home/library` | Menús, diálogos, árbol de carpetas de comparación e importación y exportación de originales. |

Los componentes funcionales de Inicio reciben recursos y eventos del shell. El shell aplica la selección, sincronización y navegación que afectan a varias vistas. Bienvenida se comunica por callbacks con su anfitrión. El HUD se comparte con MPR en una sola dirección. Los flujos que recorren varias funcionalidades se prueban en `ui/home/shell`. La comprobación estática de `internal/architecture_test.go` inspecciona todas las variantes de plataforma, y la compilación de Go verifica que el grafo sea acíclico.

La fuente de verdad son los archivos. El lector vuelve a validar cada objeto antes de mostrarlo. La identidad de paciente incluye el emisor cuando existe. Los nombres técnicos de salida se generan en destino. Cambiar de tema afecta a los controles del escritorio.

## Selección del adaptador

Se ejecutaron dos sondas independientes en Linux amd64 y se compilaron a PE32 con Go 1.27.4. Sobre el mismo CR público `testdata/4.dcm` de suyashkumar/dicom v1.1.0, la API genérica SkipPixelData de suyashkumar necesitó 2,405 ms, 32.666 B y 1.674 asignaciones por lectura. StopBeforePixels de godicom v0.40.0 necesitó 43,247 ms, 30.219.186 B y 1.564 asignaciones. Se usó testing.Benchmark en un Pentium Gold G6405 con el archivo en caché. Estas cifras corresponden a las API genéricas antes de integrar el adaptador.

Ambos proyectos usan MIT. Se eligió godicom por su acceso a cabeceras, offset del valor y generación de directorios con enlaces entre registros. El adaptador limita la sección de metadatos y filtra tags. Los códecs nativos opcionales del módulo no intervienen en la decodificación monocroma implementada. Los benchmarks del adaptador final están en PERFORMANCE.md.

Al recorrer ítems de longitud indefinida, godicom puede solicitar varias veces los bytes restantes de su entrada. Tras validar el metacabezado Part 10, el adaptador prueba los primeros 4096 bytes para las sintaxis sin deflación del dataset. Si encuentra el encabezado de Pixel Data de una imagen nativa compatible, comprueba el final declarado contra el tamaño real del original. Una cabecera más larga, un objeto de sólo copia o un directorio parcial pasan al recorrido con el límite general de 4 MiB. Los offsets continúan siendo relativos al original. La misma función atiende archivos y miembros ZIP.

## Identidad y vida de una imagen

El catálogo distingue el origen local del externo. Los visores que abren una misma versión física comparten las muestras originales aunque su tamaño exceda el presupuesto de la LRU. La última vista libera su referencia activa al cerrarse. La caché puede conservar el original dentro de su presupuesto hasta que se cierre el estudio.

El escaneo identifica cada versión con la ruta, los UID de estudio, serie e instancia, tamaño, fecha de modificación y, para un miembro ZIP, su CRC. Al detectar un cambio se reconstruyen las vistas afectadas y se descarta la miniatura anterior. Las lecturas vuelven a comprobar el original y las copias verifican SHA-256 por streaming. Un archivo suelto sustituido con los mismos UID, tamaño y fecha de modificación puede resultar indistinguible durante un escaneo de metadatos. El escaneo inicial no lee todos los píxeles para calcular hashes.

REQ-043–046 conserva filesystem como único indexador y transfer como importador/exportador. Manager comparte una LRU de metadatos y una caché de temporales, separadas de las muestras de UI. ZIP Store verifica CRC y ofrece SectionReader; Deflate se materializa por miembro y versión bajo una sesión privada. También se controla el tamaño del contenedor. Los callbacks progresivos publican la primera instancia sin esperar al primer lote. Config dispone de raíces de sesión propias para escritura no persistible, que se retiran después de los lectores. [Arquitectura y límites de fuentes](../reference/SOURCES.md).

## Localización, ayudas y sesión · REQ-063–067

`internal/shared/i18n` incorpora los diccionarios ES/EN, snapshots defensivos y un catálogo observable con mutex. Los callbacks se ejecutan fuera del lock; el adaptador Desktop usa `fyne.Do`, desuscribe al cerrar y guarda idioma en Fyne Preferences. IDs de herramientas/series/presets y metadatos originales no se traducen. Se actualizan controles existentes y bindings débiles de etiquetas/botones, sin reconstruir panes ni volúmenes MPR.

`internal/shared/help` administra temporizadores cancelables por generación; el receptor comprueba la generación de nuevo al llegar al hilo de UI. `ui/home/shell/help_layer.go` dibuja mensajes en una capa inerte, no en el stack de overlays: una ayuda no puede robar foco a un diálogo ni impedir atajos. Filas de menús propios y controles derivados notifican hover/foco/activación. Los selectores/sliders se extienden desde estructuras sin inicializar BaseWidget: copiar un widget ya extendido conserva su implementación anterior y pierde eventos/tema del derivado.

`ui/home/shell/view_lifecycle.go` conserva el catálogo y las cachés acotadas al cerrar pestañas. Cada pane cancela su trabajo y cede sus referencias visibles; MPR cancela su contexto y libera el volumen derivado. El indexador de sesión puede continuar incorporando metadatos; las marcas de pestañas cerradas impiden la apertura automática tardía. La descarga completa sigue siendo responsabilidad del cierre de aplicación y de acciones explícitas sobre fuentes.

`measurement` conserva puntos originales, confirmación y color por marca. El adaptador `ui/home/viewer2d/pane/measurement_controls.go` resuelve teclas, selección/hit testing mediante el mapping inverso/proyección existente y menús contextuales. Los gestos de presentación no mutan coordenadas. No se incorpora persistencia clínica ni exportación SR.

## Anotaciones de sesión y franja de ayuda · REQ-068–070

`measurement.Store` conserva snapshots profundos por fuente y versión, ID estable, mutex y presupuesto conservador de4MiB. No usa LRU para expulsar marcas: un cambio que excede el límite se rechaza sin alterar lo guardado. Sólo se guardan marcas completas confirmadas; los puntos incompletos/provisionales son estado del pane. `ui/home/viewer2d/pane/measurement_session.go` recupera al elegir un corte; `measurement_sync.go` coordina confirmación, color y borrado en otras vistas de la misma imagen. El versionado de originales invalida el snapshot; cerrar pestañas no lo elimina, cerrar aplicación sí. No hay escritura de anotaciones en disco ni en DICOM.

El tooltip contextual de REQ-069 y UI-045 es una capa inerte de tamaño mínimo cero en la pila de contenido. El controlador Go puro publica la clave tras el retraso de REQ-065. El shell valida su generación en la interfaz y usa el anclaje capturado cuando se activó el control. El tooltip no toma espacio de la barra y cambiar el texto no redimensiona ni redibuja el corte. Los menús propios conservan su overlay habitual y el tooltip se ubica fuera de su rectángulo. El cambio de idioma vuelve a localizar el texto visible.

## Tutorial inferior y dimensiones de paneles · REQ-071

El tutorial deja de usar PopUp/OverlayContainer: tutorialHost participa en el VBox inferior, encima del footer. Su layout separa título, texto y acciones; Omitir libera el host y su altura. El contenido raíz se refresca al abrir/cerrar para recalcular el Border inmediatamente, pues refrescar sólo el host deja su contenedor padre con la altura anterior y provoca superposición. Cambiar paso/idioma actualiza controles sin reconstruir el viewport.

PatientTabBar.MinSize reserva la altura real de su fila, incluidos iconos MPR; la constante36 anterior podía recortar los accesorios. Los menús propios respetan un techo inferior calculado con la posición del tutorial/pie, y un suelo superior bajo las pestañas. El scroll absorbe listas que exceden el espacio intermedio. TestBottomTutorialPanelSeparation contrasta rectángulos de sidebar, grilla2×2, filmstrip, pestañas, tutorial, acciones y pie; también verifica MPR e idiomas.

## Índice y presentación incremental · OPT-001

filesystem conserva las identidades OriginID/SeriesID y GroupSeries agrupa una vez con capacidades exactas y orden clínico. Las funciones de browser delegan esas identidades. session.Catalog publica un snapshot de sólo lectura con grupos ordenados, lookup por RecordKey, posiciones y vecinos que omiten objetos opacos sin cruzar origen/estudio/serie. Desktop invalida el índice al cambiar fuentes, reemplazar versiones, quitar referencias o renovar biblioteca; los filtros reutilizan modelos. El primer resultado se publica enseguida y los siguientes snapshots por crecimiento del catálogo; el progreso continúa por lote y el cierre del escaneo publica el conjunto completo.

Cada pane conserva la solicitud de raster y omite repeticiones idénticas. La selección explícita invalida esa solicitud y conserva su refresco; el reset de caché sigue preparando vecinos. Publicar una imagen actualiza sólo presentación/controles del visor activo; selección y catálogo actualizan pestañas y filmstrip. Las superficies entregadas a Fyne son inmutables y siguen visibles hasta que esté lista la sustitución de la misma serie.

El filmstrip usa un layout de altura lógica y widgets residentes alrededor del viewport; su inventario de Items no obliga a crear todos los widgets. Las muestras MPR de los tres planos actuales se reutilizan por volumen e índice; mapping, transformación, paleta, tamaño y escala determinan si hace falta otro raster. Referencias/HUD se actualizan aunque ese raster permanezca. Cerrar libera muestras, volumen y cachés de presentación.

Las anotaciones mantienen objetos visuales por marca/geometría; mover un borrador no reconstruye marcas confirmadas. Guardado JSON comparte publicación atómica de bytes ya codificados y fallback temporal explícito. Los benchmarks terminan el grupo de procesos incluso si el padre ya fue recogido. Regresiones y límites están en [verificación](TESTING.md) y las mediciones en [rendimiento](PERFORMANCE.md).
