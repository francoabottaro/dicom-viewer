# Guía de uso del visor · REQ-055–073

[English](GUIDE.en.md) · [Índice de documentación](../README.md)

El visor abre originales DICOM en lectura y funciona offline. Para los formatos y plataformas verificados consulte [compatibilidad y limitaciones](../reference/COMPATIBILITY.md).

## Bienvenida y recientes

En la cabecera de Bienvenida, **ES / EN** cambia el idioma y lo guarda en las preferencias de Fyne. **Archivo → Inicio** vuelve a mostrar ese control. Toda la aplicación usa el tema oscuro.

- **Abrir carpeta** permite incluir subcarpetas. **Abrir ZIP** muestra archivos ZIP válidos con extensión `.zip`, incluidas las mayúsculas, junto con las carpetas para navegar. Ctrl/Cmd+O abre archivos, Ctrl/Cmd+Mayús+O abre carpetas y el menú secundario del fondo permite abrir DICOM o DICOMDIR. También se pueden arrastrar orígenes sobre la ventana.
- Ctrl/Cmd+F enfoca la búsqueda de Bienvenida. La búsqueda filtra mientras se escribe por paciente, estudio, modalidad y origen, como Carpeta o ZIP. El orden puede seguir el último acceso, la fecha de estudio o el título en sentido A–Z o Z–A. **Sólo favoritos** se combina con la búsqueda. La lista se desplaza dentro de la ventana y el contador refleja los resultados filtrados.
- **Agrupar por paciente** reúne orígenes cuando coinciden el identificador, el emisor y la información demográfica disponible. La primera cabecera se abre por defecto. Pulse cualquier cabecera para contraerla o expandirla. Si falta una identidad confirmada, los accesos con el mismo nombre DICOM y la misma edad al estudio pueden aparecer bajo **Posible coincidencia**. Las diferencias de edad o de datos identificativos mantienen los accesos separados. Pulse la cabecera para plegarla. La papelera de la cabecera ofrece **Eliminar paciente** y muestra cuántos accesos del grupo se quitarán de recientes. Para editar o quitar un solo acceso, use el lápiz de su fila. Una carpeta o ZIP con varios estudios sigue abriendo el selector del visor para explorarlos.
- Pulse una fila o use Enter para abrir el origen seleccionado. La estrella alterna el favorito. Desde el menú secundario puede localizar un origen movido conservando su alias, favorito y fecha.

## Nombres, orígenes desconectados y privacidad

El lápiz del estudio edita el alias de recientes. El lápiz del paciente edita el nombre visible en Bienvenida. Dejar el campo vacío recupera el nombre original. **Eliminar estudio** retira ese acceso de recientes. **Eliminar paciente** retira todos sus accesos identificados, incluidos los ocultos por filtros. Ambos cambios piden confirmación, se guardan junto al visor y conservan los archivos DICOM.

## Selector de archivos y carpetas

En el selector, un clic selecciona; doble clic o Enter entra en la carpeta. Abrir confirma la carpeta seleccionada o los archivos marcados; el doble clic en un archivo también permite abrirlo.

## Abrir, consultar y transportar estudios

Abra archivos, carpetas, ZIP o DICOMDIR desde Archivo; también puede pasar rutas como argumentos o arrastrarlas sobre la ventana. Abrir un origen externo permite consultarlo sin copiarlo. En Abrir carpeta, active **Incluir subcarpetas** si lo necesita; Abrir archivo admite varios archivos. El visor omite archivos/carpetas ocultos y carpetas llamadas index. **Archivo → Inicio** vuelve a la bienvenida en la misma ventana.

**Archivo → Agregar a biblioteca** permite revisar recuento, espacio y selección antes de copiar. Puede conservar un ZIP completo; para copiar sólo determinadas instancias, desmarque esa opción y autorice su extracción. **Mi biblioteca** descubre los originales de studies/: puede copiarlos manualmente y pulsar **Actualizar biblioteca**, o elegir otra raíz. El explorador reúne las series externas y las de la biblioteca. Quitar accesos de Bienvenida y cerrar vistas conserva los archivos originales.

**Exportar estudio** acepta imagen, serie, estudio o varios estudios; **Crear paquete portable** añade un visor local del destino elegido. Los DICOM conservan sus datos identificables y el ZIP ordinario no está cifrado. Consulte [almacenamiento y medios no escribibles](../reference/PORTABILITY.md) antes de usar una biblioteca temporal.

## Explorar y comparar

En **Paneles** o **Ver → Paneles**, cada opción del visor 2D tiene un diagrama junto a su nombre. Los recuadros muestran la posición de los paneles. La opción **3 paneles · 1 izq. / 2 der.** deja un panel de altura completa a la izquierda y dos apilados a la derecha. Pulse un panel y elija la serie que quiere ver allí. Un doble clic expande el panel y otro recupera la distribución.

El **Explorador DICOM** de la izquierda muestra cuántas series coinciden con los filtros. Cada serie ocupa una tarjeta vertical con una miniatura de un corte central, el número de cortes sobre la imagen y el nombre debajo. Las tarjetas se agrupan por fecha y la lista se puede desplazar. La búsqueda incluye metadatos y rutas, también dentro de ZIP. Pulse el visor de destino y luego una serie para cargarla. La flecha izquierda oculta el explorador y la derecha lo muestra. La tira derecha selecciona cortes. Los botones Subir y Bajar desplazan las miniaturas de la tira.

Cuando hay series en subcarpetas, el selector **Todas las carpetas** permite elegir una ubicación del disco o de un ZIP. Una tarjeta abre una imagen de la carpeta elegida y permite recorrer la serie completa. Para leer todas las subcarpetas desde el disco, navegue hasta la carpeta superior, marque **Incluir subcarpetas** y pulse **Abrir carpeta actual**. Use **Abrir seleccionada** para abrir una subcarpeta resaltada.

En **Ver → Comparar carpetas → Elegir carpeta para comparar…**, elija la raíz. **Comparar subcarpetas** muestra una imagen por subcarpeta, hasta cuatro. **Comparar imágenes de la carpeta** muestra hasta cuatro imágenes de ese nivel en orden de estudio y serie. Dos imágenes ocupan dos paneles y tres o cuatro usan una cuadrícula 2 × 2. Cada panel identifica carpeta y archivo. La rueda y las flechas recorren el grupo asignado o la serie activa fuera de la comparación.

Al navegar se mantienen zoom, encuadre, ventana/nivel manual e inversión de la serie y permanece la imagen anterior hasta que esté lista la siguiente. **Restaurar** recupera el ajuste inicial. No hay reproducción automática. La opción Bajo consumo desactiva la preparación de cortes vecinos.

## Idioma

El selector **ES / EN** de Bienvenida cambia el idioma al instante. Se guarda en las preferencias de Fyne del usuario. No modifica nombres del DICOM, píxeles, identificadores, pestañas, zoom ni mediciones. Los nombres de presets del fabricante se conservan; las opciones propias se traducen. Los recursos ES/EN están incorporados y funcionan offline.

## Escritorio y herramientas

La barra reúne archivos y presets, controles de imagen y herramientas de análisis. El último grupo incluye mediciones, MPR 2D, MPR 3D, distribución y pantalla completa. El pie contiene paneo y zoom con porcentaje real. El indicador aparece mientras hay actividad. El deslizador es logarítmico respecto al ajuste inicial; el porcentaje coincide con la escala efectiva del HUD. MPR 2D ofrece los botones Zoom simple y Zoom múltiple. Los botones de las barras usan iconos con ayuda al pasar el cursor. Archivo → Inicio conserva sus etiquetas de texto. Los dos modos se abren también desde Ver.

El HUD de cuatro esquinas muestra paciente, adquisición, frame/zoom/ventana, valor bajo el cursor y datos de serie; usa — si falta un dato y sólo indica HU si la transformación declara esa unidad. Las reglas respetan espaciado y zoom; la orientación anatómica sigue rotación y volteos.

El menú de ajustes agrupa WW/WC y presentación original; LUT/VOI y Opciones avanzadas (inversión del índice/rampa); sincronización y atajos. Las LUT y funciones VOI están siempre accesibles. Los menús propios se ubican debajo de las pestañas y se desplazan internamente si no caben.

## Cerrar y reabrir vistas

El botón **×** retira una vista, cancela su render/build y limpia sus imágenes visibles. **El estudio sigue cargado en la sesión**: seleccione su tarjeta en el explorador para reabrir una pestaña sin volver a indexarlo. Cerrar la última pestaña deja el viewport vacío y el explorador disponible. No borra catálogo, recientes, favoritos ni originales. La caché de imágenes continúa limitada por bytes: una imagen que haya sido desalojada deberá decodificarse de nuevo. Cerrar la aplicación libera la sesión completa. Esto sustituye el comportamiento de descarga automática de REQ-062.

## Ayudas y tutoriales

La ayuda aparece en un cuadro flotante junto a la herramienta después de **300 ms** y se oculta **120 ms** después de retirar el cursor. Activar o enfocar un control la muestra de inmediato. El cuadro usa hasta dos líneas y busca espacio debajo, encima o al lado del control. En **Bajo consumo**, usa una sola línea con puntos suspensivos si el texto no cabe. El visor conserva el foco, los atajos y el encuadre. Los menús de herramientas muestran ayuda al pasar el cursor o recibir el foco. Los menús nativos muestran la explicación al activar la opción.

En **Ver → Tutorial de navegación / Tutorial de mediciones** hay dos recorridos bilingües con Anterior, Siguiente y **Omitir** en todos los pasos. Se acoplan en la parte inferior, encima del pie y fuera de la imagen; al cerrarlos se recupera ese espacio. Puede practicar en la interfaz; el recorrido no modifica estudios ni crea marcas automáticamente. Omitir o terminar guarda la preferencia y siempre puede reabrirlo desde Ver. No se abren automáticamente para interrumpir una lectura.

## Mediciones y anotaciones

Para medir en 2D, elija Distancia, Ángulo o Flecha y marque dos puntos (tres para Ángulo). Con **Área rectangular**, marque dos esquinas opuestas para calcular el área en mm² según el espaciado disponible o en px². Al completar los puntos aparece una marca provisional. **Enter**, empezar otra marca o pasar a otro corte confirma la medición completa. Si faltan puntos al cambiar de corte, se descarta el trazado incompleto. Texto usa su diálogo de confirmación. **Escape** elimina el primer punto de la medición en curso o vuelve al trazado si estaba completa y era provisional. **Suprimir** borra todas las mediciones y el trazado en curso del corte activo. Las mediciones de otros cortes se conservan. Estas teclas siguen disponibles mientras escribe en un campo de texto.

Con Mover u otra herramienta ajena al trazado, pulse una marca para seleccionarla. Con clic derecho sobre ella, **Color de medición** cambia sólo su color; **Eliminar medición** la borra. Texto conserva edición de contenido y fondo. Las coordenadas se almacenan en el espacio original de la imagen del corte; zoom, paneo, rotación, ventana/nivel y redimensionamiento sólo cambian su proyección. Las mediciones MPR siguen sin estar soportadas: use la pestaña2D. Las marcas confirmadas se guardan en memoria por imagen y versión: al avanzar/retroceder no desaparecen del estudio y al volver a su corte recuperan posición y color. No se proyectan sobre cortes distintos. También se recuperan al cerrar y reabrir una pestaña durante la sesión. Dos vistas de la misma imagen comparten cambios de color/borrado. Reemplazar el original invalida esas marcas; salir de la aplicación las descarta. El presupuesto inicial de anotaciones es4MiB contabilizados conservadoramente; si no admite un cambio se informa y se conserva la versión anterior, sin expulsar otras marcas. Las marcas no se escriben en el DICOM ni se exportan como Structured Report.

## Presentación, MPR y almacenamiento

[Presentación, presets y LUT](DISPLAY.md) y [MPR ortogonal](MPR.md) amplían las herramientas específicas. [Portabilidad y almacenamiento](../reference/PORTABILITY.md) explica la biblioteca, FAT32 y qué ocurre cuando el medio no permite escribir. Los detalles de archivos de preferencias y límites de previews están en [historial, nombres y vistas previas](../reference/SOURCES.md#historial-nombres-y-vistas-previas).
