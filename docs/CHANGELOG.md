# Cambios

## 0.1.2

- **Abrir carpeta actual** abre la ruta que muestra el diálogo y aplica **Incluir subcarpetas**. **Abrir seleccionada** abre la subcarpeta resaltada. [UI-083](fix.md#tareas-cerradas)
- **Todas las carpetas** en el Explorador DICOM permite elegir subcarpetas del disco o de un ZIP. Cada tarjeta conserva el recuento de la serie completa y abre un corte de la carpeta elegida. [UI-082](fix.md#tareas-cerradas)

## 0.1.1

- **Abrir ZIP** comprueba la extensión y la estructura del archivo en Bienvenida y Archivo. Mantiene la navegación por carpetas y oculta los archivos renombrados y los ZIP dañados.
- Los README separan las instrucciones de Windows y Linux. El README en español explica las funciones básicas y muestra capturas con un estudio sintético.
- Paquetes portables para Linux x64, x86 y ARM64, y Windows x64 y x86. Cada descarga incluye el visor, sus licencias y la suma de verificación publicada.

## 0.1.0 · Versión en validación

- UI-031/REQ-072 retira el indicador visual del atajo de búsqueda del pie de Bienvenida e Inicio. Ctrl+F o ⌘F sigue enfocando la búsqueda.
- UI-030/REQ-072 incorpora el logo del visor en Bienvenida e Inicio, y amplía el título, los controles y el texto de recientes.
- UI-029/REQ-073 distingue con papelera la acción de quitar una coincidencia de Recientes y conserva el lápiz para editar. Los formularios identifican Guardar y Eliminar con sus iconos.
- UI-028/REQ-073 recupera el lápiz y la confirmación de **Eliminar paciente** en las posibles coincidencias. La confirmación muestra cuántos accesos se quitarán del historial.
- UI-027/REQ-073 añade coincidencias visuales por nombre DICOM y edad al agrupar recientes en Bienvenida. Cada acceso se puede abrir y editar por separado.
- UI-026/REQ-072 ajusta la cruz azul de Bienvenida, los filtros, los distintivos y la indicación de búsqueda. La compilación habitual y los paquetes incluyen la actualización.
- UI-025/REQ-072 rediseña Bienvenida con filas compactas, búsqueda y orden, grupos plegables y borrado confirmado desde los lápices. El idioma y el tema global se cambian en Bienvenida.

- MPR-011/REQ-042 abre MPR 2D y MPR 3D en pestañas independientes desde Ver y la barra de herramientas.

- MPR-009/REQ-042 muestra el estado del escaneo al solicitar MPR antes de terminar la indexación del origen seleccionado.
- MPR-010/REQ-042 escribe los atributos condicionales Laterality y PatientOrientation en los derivados de caché. La lateralidad se conserva si toda la pila aporta el mismo valor válido.
- REQ-042/023 reconstruye el volumen y extrae planos por filas contiguas cuando la orientación lo permite. La escritura de derivados reutiliza un búfer privado para los píxeles.
- TASK-013/REQ-017,019 libera el drawable de las tarjetas que salen del filtro y evita rasterizar un icono SVG para un widget descartado.
- TASK-013/REQ-017,019 reutiliza la disposición del HUD con el mismo tamaño y los mismos datos. Las compilaciones usan el cursor fijo de Fyne para evitar repintados en reposo. Los indicadores de actividad mantienen su texto y muestran tres puntos estáticos.
- TASK-013/REQ-017,019,023 actualiza el borde, título y contador de las tarjetas de series por separado. La búsqueda evita refrescar dos veces el contenido y actualizar selectores que conservan sus opciones.
- PORT-010/REQ-033 escribe RecordInUseFlag como US en los registros DICOMDIR antes de calcular sus offsets.

- QA-001 verifica portabilidad y pruebas del escritorio. El empaquetado admite `--dist` antes de los destinos, el smoke selecciona Mi biblioteca explícitamente y el ensayo FAT32 conserva un temporal privado del sistema para ZIP Deflate.

- MPR-008/REQ-042 corrige el falso aviso de espaciado irregular por redondeo del primer paso. Los intervalos y la grilla se validan con el paso calculado a partir de toda la pila, para el MPR ortogonal 2D y la proyección 3D.

- MPR-007/REQ-042: vista ortogonal 3D experimental en la pestaña MPR, con proyección isométrica de los cortes, deslizadores sincronizados y visibilidad por plano. [Uso](user/MPR.md#vista-ortogonal-3d-experimental).

- OPT-001/REQ-014,017,019–024,040,042,050,054,064,070: comparte agrupación e índice clínico, reutiliza modelos y actualiza la presentación sin reconstruir todo el escritorio. Evita renders idénticos conservando refresco explícito, vecinos y raster anterior durante navegación; virtualiza widgets del filmstrip, reutiliza muestras MPR y objetos de anotaciones. Unifica publicación JSON y retira descendientes de benchmarks. Añade regresiones y comparación de velocidad anterior/final con resultados y pendientes en boards.

- MAINT-005/REQ-021,024,026,040,054,055–071: deja en raíz AGENTS, boards y los README ES/EN; mueve reglas, especificación, historial y catálogo de scripts a docs. Reduce duplicación de los README, reúne procedimientos en guías y documenta cómo generar los paquetes locales. Agrupa registros históricos y conserva evidencia reciente con hashes, sin imágenes ni cambios de código.

- MAINT-004/REQ-020–026,040,046,054,071: scripts organizados por responsabilidad, verificación del viewport y cuatro vistas identificadas, resultados y artefactos obligatorios, manifiestos/hashes coherentes, validación File-set bajo -O y procesos con límites. `make clean` conserva dist; `make distclean` retira sus artefactos conocidos. Añade regresiones de herramientas y actualiza Make/CI y documentación.

- MAINT-003/REQ-021,024,026,040,055–071: documentación organizada en uso, desarrollo, referencia y evidencia. Unifica bienvenida/interfaz en guía ES/EN, portabilidad/FAT32 y compatibilidad/limitaciones; conserva el informe histórico FAT32 y actualiza enlaces/anclas. Retira docs/img y sus enlaces por pedido explícito del usuario, conservando resultados escritos y recursos de la aplicación.

- MAINT-002/REQ-017,021,022,044,064,070,071: UI organizada en paquetes de escritorio, bienvenida, explorador, selector, presentación, referencias MPR, componentes y temas. Caché y referencias de originales compartidos en `internal/session`, sin Fyne. Archivos grandes divididos por responsabilidad, callbacks explícitos del visor 2D y propagación de mediciones centralizada. Se conservan API de arranque, comportamiento y pruebas; [mapa de arquitectura](development/ARCHITECTURE.md).

- UI-024/REQ-071: tutoriales acoplados abajo, fuera del viewport y encima del pie. Corrige altura de pestañas con accesorios MPR, actualización del layout al abrir/cerrar y límites de desplegables para que no cubran tutorial ni controles inferiores.

- UI-023/REQ-068–070: cuatro secciones de herramientas, ajustes por función con LUT/VOI siempre accesibles, avanzadas de índice/rampa, menús debajo de pestañas y ayuda en franja separada del corte/HUD. Mediciones confirmadas conservadas por corte y versión durante la sesión, sincronizadas en dos vistas y recuperables tras navegar o reabrir pestaña; presupuesto explícito sin descarte silencioso.

- UI-022/REQ-063–067: ES/EN observable en vivo y preferencia Fyne, ayudas cancelables300/120ms, tutoriales bilingües con Omitir y acceso desde Ver. Cerrar pestañas conserva el catálogo y permite reabrir sin indexación (sustituye descarga REQ-062). Mediciones con Enter/Escape/Suprimir, selección, color individual y coordenadas originales conservadas. Guías ES/EN.

- UI-021/REQ-060–062: toolbar en tres grupos con iconos y ajustes de visualización junto a W/L. Mover y zoom pasan al pie compacto, sin duplicación superior; porcentaje coherente con HUD y zoom simple/múltiple MPR. El cierre de la última vista descarga el estudio, cancela trabajos y libera cachés activas, conservando originales y biblioteca.

- UI-020/REQ-059: bienvenida sin tres puntos ni contador de accesos, vaciado confirmado abajo y opciones secundarias con clic derecho. Selector con un clic para seleccionar y doble clic/Enter para navegar. Nombre de paciente extraído del DICOM editable sólo en Welcome, con persistencia privada separada y restauración al original; no altera el estudio ni crea otra identidad.

- UI-019/REQ-055–058: bienvenida basada en Wellcome-Visor.png, acciones Carpeta/ZIP/Comparar, encabezado y botones compactables, temas claro/oscuro, lista virtual con miniaturas bajo demanda, grupos por identidad DICOM confirmada, páginas de cinco más diez, favoritos y menú contextual. Se conserva apertura DICOM/arrastre/atajos; vaciar exige confirmación, desconectados pueden relocalizarse y no se borran originales.

- RES-001/REQ-017,020,050: la cola libera las referencias de trabajos retirados y reutiliza su array al priorizar el visor visible. Evita retener imágenes capturadas por closures y reduce asignaciones durante ráfagas, manteniendo cancelación y orden.

- REQ-047–054: pipeline común2D/MPR, ventanas/VOI múltiples y explicaciones, descriptores implícitos US/SS, funciones estándar/finitos y polaridad/inversión separadas. Presets CT y tablas RGB propias embebidos, automático/rango sin padding y estable por serie, caché de tablas limitada por bytes/contenido. Selector e inversión en barra, opciones avanzadas ocultables, preferencias versionadas portables sin estado médico, sincronización conservadora y atajos editables. RGB/YBR/PALETTE y multiframe siguen sin representación validada. [Diseño](user/DISPLAY.md).

- REQ-042/MPR-006: selector de zoom simple/múltiple con dos iconos junto al nombre de la pestaña MPR activa. Arrastre/Ctrl+rueda acerca el panel activo o los tres; conserva elección por pestaña, HUD y referencias, sin controles nuevos en 2D.

- REQ-042/MPR-005: referencias MPR con eje X azul RGB, eje Y rojo RGB y recuadro verde RGB sin relleno en el centro, fijo en pantalla y sincronizado entre planos.

- REQ-043–046: StudySource compartido sin duplicar catálogo/transferencias, ZIP64 acotado y nombres CP437/UTF-8, orden geométrico de series y recuperación confinada de DICOMDIR incompletos. LRU separadas de metadatos/temporales, acceso directo Store y extracción selectiva reutilizable Deflate con referencias protegidas. Sesión privada para escritura no persistible, con avisos y biblioteca original conservada. Vecinos inmediatos según presupuesto, dirección preferente y trabajo cancelable. Se mantienen exportaciones originales verificadas y UI/MPR existentes. [Diseño y límites](reference/SOURCES.md).

- REQ-042: botón MPR y pestaña independiente con tres planos ortogonales, crosshair y presentación física compartida. Reconstrucción nativa por filas/columnas, geometría validada, derivados DICOM con nuevos UID y caché privada de usuario verificable. Construcción/render cancelables; conserva pestaña 2D, originales y flujo portable. Pilas oblicuas, tilt y separación irregular se rechazan. [Detalles y límites](user/MPR.md).

- Visor monocromo de radiografías con comparación, medidas y cuatro distribuciones.
- Biblioteca portable en archivos, lectura externa, importación verificable, exportación y paquetes con visor.
- El refinamiento sustituyó la activación manual de la portabilidad por descubrimiento automático junto al ejecutable.
- El tablero registra las plataformas ensayadas y las validaciones aún pendientes.
- Se aceleró el renderizado de 1080p y 4K y se corrigió la selección rápida de visor mediante el mouse.
- Las vistas de una misma fuente comparten muestras y reconocen los cambios de versión al actualizar. Una selección obsoleta se rechaza al copiar o eliminar.
- La importación y la exportación informan si el destino se llena mientras se valida una cabecera DICOM. Se probaron la retirada virtual de un medio y la lectura de la biblioteca sobre FAT32.
- Al descubrir radiografías con secuencias DICOM de longitud indefinida, el visor prueba los primeros 4 KiB e inspecciona el resto de la cabecera cuando es necesario. Se comprobaron los píxeles y grises de una CR pública y el recorrido de importación y exportación por ZIP.
- El panel muestra las subcarpetas de los estudios y los ZIP. El selector y el descubrimiento omiten entradas ocultas. Layout permite comparar hasta cuatro imágenes de una carpeta o una imagen por subcarpeta. Cada visor identifica su archivo y permite navegar dentro de su grupo.
- Inicio con apertura de ZIP, carpeta y DICOM, recientes por fecha, alias opcionales y favoritos. Los accesos se conservan en la configuración portable.
- La bienvenida se presenta en un panel flotante sobre el visor clásico. Las operaciones de lectura, carga, render e importación/exportación muestran actividad y su acción en curso.
- El arranque muestra sólo la bienvenida. El visor clásico se construye en esa misma ventana al continuar o elegir un origen.
- La bienvenida usa ZIP azul, carpeta gris y DICOM con borde gris y fondo transparente. El estado vacío de recientes queda centrado. Se retiró Continuar al visor.
- Los recientes ocupan todo el ancho de bienvenida, con Ver más… junto a Vaciar recientes y las aperturas en una fila debajo. Se retiraron Abrir estudio y Listo.
- Las carpetas index se omiten del selector, biblioteca y recientes, también dentro de ZIP y al seguir DICOMDIR.
- Mediciones captura los puntos antes del reconocimiento de doble clic y admite arrastre. Las anotaciones de texto permiten edición, color, fondo y eliminación individual con marco fino; pantalla completa ofrece Modo ventana. Estrella y lápiz quedan a la derecha sin fondo, con favorito amarillo de contorno negro.
- Editar acceso reciente usa un modal oscuro con radio 12, padding 24, cierre X en el encabezado, formulario en dos columnas y botones Quitar de contorno rojo y Guardar azul con check a la derecha. El diseño queda limitado a ese componente.
- Bienvenida compacta #181818 con interruptor de favoritos, filas de 46 puntos, fechas menores, hover de borde redondeado, estrellas amarillas/grises y pie de tres columnas iguales con separación 10. Vaciar recientes usa texto rojo y Ver más (N) sólo aparece cuando quedan accesos ocultos, también al filtrar.
- Escritorio principal en tonos carbón con nueve cápsulas, Abrir azul, iconos lineales y estados activos sincronizados con los atajos. Lateral de 270 puntos con lupa, árbol indentado y miniaturas 40×40 redondeadas; HUD gris con orientación real y visor negro. Se conservan modos automático/claro, comparación, mediciones y bienvenida.

- El árbol del lateral se sustituye por un explorador visual de series agrupadas por fecha, dos selectores y búsqueda. Tarjetas de 180×180 con recuento ámbar y estados azul/gris, miniaturas asíncronas sólo visibles y caché acotada. La selección carga en el visor activo y navega dentro de su serie; Layout conserva las comparaciones con Elegir carpeta para comparar….

- Cambiar de imagen, refrescar un original o volver a seleccionar su tarjeta conserva el zoom y la geometría de cada visor. La recarga sigue sustituyendo los píxeles obsoletos; Restaurar y la primera apertura en un visor vacío mantienen el ajuste inicial.

- Recorrido fluido de series sólo con la rueda: intercambio de frames completos sin vaciar la pantalla, zoom/ventana manual/inversión conservados y cancelación de destinos obsoletos. Se prepara un vecino en la LRU existente y se evita guardar recientes por corte; no hay Play ni reproducción automática.

- Viewport con HUD transparente en cuatro esquinas, lectura de píxel bajo cursor, metadatos clínicos reales y reglas físicas adaptables. Pestañas de pacientes con cierre visible y filmstrip derecho de cortes con selección sincronizada; se retira la barra inferior y se mantiene actividad arriba. Las miniaturas visibles comparten caché/worker. Se priorizan los cosenos de ImageOrientationPatient cuando están presentes.
