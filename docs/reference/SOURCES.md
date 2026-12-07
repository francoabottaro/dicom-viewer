# Fuentes, almacenamiento y ZIP · REQ-043–046

Se conserva el flujo **abrir externos → inspeccionar → agregar por copia → exportar originales**. No se sustituye el visor 2D/MPR ni se añade un catálogo paralelo, base de datos, Java, servicios de red o plugins.

La referencia funcional Weasis3.0.4 extrae un ZIP a un temporal, busca DICOMDIR raíz y, si falta, recorre los archivos. Nuestro acceso comienza por el índice y selecciona miembros bajo demanda. [Código de importación de esa versión](https://raw.githubusercontent.com/nroduit/Weasis/3.0.4/weasis-dicom/weasis-dicom-explorer/src/main/java/org/weasis/dicom/explorer/DicomZipImport.java). Su selección de exportación local DICOM/DICOM ZIP y la opción de DICOMDIR se conservan como referencia de uso; las copias de este visor se verifican byte a byte. [Exportación local3.0.4](https://raw.githubusercontent.com/nroduit/Weasis/3.0.4/weasis-dicom/weasis-dicom-explorer/src/main/java/org/weasis/dicom/explorer/LocalExport.java). No se incorpora código de Weasis ni se afirma equivalencia de códecs o validación clínica.

## Componentes reutilizados

| Componente | Función |
|---|---|
| `source.StudySource` / `Descriptor` | Original inmutable dentro de un archivo, carpeta, ZIP o conjunto referido por DICOMDIR. `Open` da un stream; `RandomAccess` da ReaderAt, tamaño y cierre. Sin dependencias de UI o decodificador. |
| `filesystem.Item` / `Manager` / `Scan` | Único modelo de instancia e indexador. Enumera raíces autorizadas, resuelve índices y agrupa; Manager comparte metadatos y temporales. La UI y transfer usan ese mismo catálogo. |
| `dicom.Read` / `DecodeReader` | Metadatos acotados y píxeles nativos; ReaderAt evita exigir un archivo físico para toda fuente. Se conserva Decode(*os.File) como adaptador. |
| `cache.Metadata`, `cache.Cache`, `source.TempCache` | LRU separadas de metadatos, muestras decodificadas y archivos temporales, con presupuestos independientes. |
| `config.Store` | Raíz portable, preferencias y accesos existentes; fallback privado de sesión cuando no hay escritura. |
| `transfer` | Importación/exportación existentes, sin pasar por imágenes de presentación ni modificar Transfer Syntax UID. |

La carpeta y un archivo individual sólo difieren en su enumeración; los objetos de DICOMDIR se representan como los mismos Item. Una serie y un estudio se seleccionan dentro de su origen visible, de modo que una copia temporal no se confunda con el original de sólo lectura.

## Estrategias automáticas

Indexar ZIP sólo lee directorio central y prefijos de metadatos; no extrae Pixel Data ni todos los miembros. Se publica inmediatamente la primera instancia encontrada y después se agrupan actualizaciones. Se priorizan DICOMDIR raíz, índices anidados y referencias confinadas. Un índice roto o con referencias ausentes permite recuperar objetos mediante el mismo escáner dentro de su raíz y respetando recursión/ocultos. Abrir una carpeta descubre también archivos no enumerados por su índice. En ZIP se recorre el resto de los miembros después de los índices, sin procesar ZIP anidados.

- **Store:** verifica CRC completo y usa un SectionReader directamente sobre el miembro. No crea archivo temporal ni carga el contenedor en RAM.
- **Deflate:** para el acceso aleatorio del lector, descomprime exclusivamente el miembro elegido a un archivo privado y verifica tamaño/CRC. Se reutiliza por versión mientras cabe en la LRU. No exige al usuario elegir un modo ni extrae un estudio entero.
- **Transferencias:** usan streams directamente, sin pasar por esta caché de archivos para copiar/exportar.

La extracción completa sólo existe como escenario de comparación en las pruebas de rendimiento. [Mediciones y reproducción](../development/PERFORMANCE.md#refinamiento-de-fuentes-req-046).

## Límites y nombres

ZIP Store/Deflate y ZIP64 **de un volumen**, incluidos offsets superiores a4GiB. Antes de `archive/zip.NewReader` se verifican EOCD/locator ZIP64, longitudes, posición y recuento real del directorio central, con aritmética64bits y límites antes de reservar la tabla. Se conserva el máximo de8MiB de directorio central.

Valores iniciales:10000 entradas,256MiB por miembro,4GiB descomprimidos totales y relación1000. `settings.json` permite configurarlos en `ZIP`: hasta50000 entradas,1GiB por miembro,64GiB totales y relación4000. ZIP64 no elimina esos límites ni el de FAT32. Se rechazan cifrado, métodos desconocidos, volúmenes múltiples, enlaces/entradas especiales, rutas absolutas o que escapan, ADS y nombres incompatibles con distribución portable.

Las rutas se validan después de decodificar los nombres: UTF-8 declarado debe ser válido; para nombres antiguos no UTF-8 se usa CP437, conservando UTF-8 válido sin bandera como hace Go. Se rechazan duplicados, colisiones de mayúsculas/NFC y conflictos archivo/directorio. Los nombres del ZIP nunca se utilizan para nombrar temporales de visualización. Los miembros no DICOM se omiten para visualizar y nunca se ejecutan; conservar un ZIP completo mantiene sus adjuntos, como indica el diálogo existente.

Los tamaños declarados no bastan: las lecturas están acotadas y rechazan más/menos bytes de los esperados. CRC se verifica al leer el miembro completo. Un prefijo de metadatos no certifica todos los píxeles; visualizar/copiar los comprueba antes de aceptar la salida. La exportación verifica además SHA-256 por relectura y publica sólo una transacción completa; un DICOMDIR de una selección parcial se genera de nuevo, sin copiar un índice obsoleto. Los tres modos ZIP y los objetos sólo de copia siguen disponibles.

Se detecta DICOM por estructura incluso sin extensión. El adaptador sigue exigiendo Part10: los datasets sin preámbulo/metacabezado no están soportados y se rechazan, en vez de adivinar la sintaxis. No se amplía el soporte de transferencias comprimidas ni multiframe. [Matriz DICOM](DICOM_SUPPORT.md).

Dentro de una serie con orientación/posición completas y consistentes, el orden usa la proyección de ImagePositionPatient sobre la normal de ImageOrientationPatient. Se valida la serie entera antes de ordenar para no mezclar comparaciones geométricas y alternativas no transitivas. Si falta geometría o cambia orientación se usan atributos DICOM de estudio/serie/instancia y la ruta únicamente para desempatar. El orden2D admite normales oblicuas válidas; MPR conserva sus validaciones más restrictivas.

## Cachés y sólo lectura

Presupuestos iniciales configurables, expresados en bytes:

| Caché | amd64/arm64 | Windows/Linux386 | Bajo consumo |
|---|---:|---:|---:|
| Imágenes decodificadas |32MiB|16MiB|hasta8MiB|
| Metadatos |4MiB|2MiB|hasta1MiB|
| Archivos temporales |128MiB|64MiB|hasta32MiB|

Ejemplo parcial de `config/settings.json`: `{"Cache":{"Images":33554432,"Metadata":4194304,"Temporary":134217728}}`. La validación admite imágenes1–128MiB, metadatos64KiB–16MiB y temporales1MiB–1GiB. Archivo → Recursos muestra sus consumos. Los metadatos reutilizables excluyen LUT/píxeles; el catálogo visible tiene su propia vida. Los presupuestos no equivalen al RSS total: imágenes activas, LUT, superficies, fuentes, librerías y el volumen MPR explícito añaden memoria. [Límites MPR](../user/MPR.md).

Los temporales reservan bytes antes de extraer; un error/cancelación elimina el parcial. Las lecturas concurrentes de una versión comparten la construcción y cada lease abre su propio descriptor. Sólo se evictan entradas sin lectores; cerrar estudio programa liberación en el worker. Reducir un presupuesto no elimina un archivo en uso: se libera cuando acaba su última lectura. Los dos workers existentes mantienen el paralelismo acotado y la imagen visible tiene prioridad. Se preparan los vecinos anterior/posterior inmediatos si caben juntos en la LRU de píxeles; si sólo cabe uno se prioriza la dirección de navegación. Bajo consumo desactiva esa preparación.

La prueba de1000 estudios detectó además trabajo innecesario del lateral: etiquetas duplicadas recalculadas por colisión y renderers de tarjetas fuera de pantalla. Los nombres se compactan una vez por reconstrucción del selector, con sufijos incrementales y un límite de trabajo de texto. El VScroll/VBox conserva fechas, alturas y tarjetas, pero usa celdas ligeras para las filas fuera de pantalla y sólo adjunta sus widgets al entrar en el área visible. Se mantienen identidad, selección azul, búsqueda y desplazamiento. No se afirma que el catálogo o las cachés internas de Fyne tengan un límite total de RSS.

La caché selectiva crea su directorio aleatorio de sesión bajo `cache/` junto al programa. Si no se puede escribir o proteger, usa un directorio privado del SO y lo informa. POSIX usa0700/0600; Windows aplica una DACL protegida y heredable para el usuario antes de escribir datos. En FAT o un medio que no pueda garantizar esa protección se intenta el temporal del sistema. No se utiliza el directorio de trabajo como almacenamiento.

Ante biblioteca no escribible, el diálogo de importación advierte antes de Copiar que el destino será temporal. Se añade esa raíz de sesión a Mi biblioteca sin sustituir la configurada y se mantiene un aviso visible. Las copias de sesión se excluyen de recientes y se eliminan al cerrar: deben exportarse a un destino permanente para conservarlas. El diálogo de exportación ofrece un destino temporal si `exports/` no es escribible y permite cambiarlo; advierte de su eliminación. Las preferencias fallidas se mantienen en memoria y en config de la sesión privada, devolviendo el aviso de que no persistirán.

Al terminar los workers se cierran cachés y se retira únicamente la sesión propia. No se borra un original externo, la biblioteca configurada ni cachés ajenas. Un cierre forzoso puede dejar directorios privados `.dicom-session-*` o `.dicom-portable-*`; sólo deben retirarse manualmente después de comprobar que ningún proceso los utiliza. Los datos médicos temporales no están cifrados. La caché MPR persistente bajo UserCacheDir sigue siendo la excepción explícita de REQ-042 y se documenta por separado.

La clave de reutilización usa ruta/UID/tamaño/mtime y, para ZIP, tamaño del contenedor/miembro y CRC. Reemplazar bytes manteniendo todos esos atributos puede no detectarse en un escaneo. No se promete autenticación mediante CRC ni se calculan hashes de todos los píxeles al iniciar. No hay logs con identidades/rutas médicas, escaneo del equipo completo ni conexiones de red añadidas.

## Historial, nombres y vistas previas

La bienvenida reutiliza ventana, selector, indexador, workers y persistencia existentes según REQ-055–059 y REQ-072. La [guía de uso](../user/GUIDE.es.md#bienvenida-y-recientes) describe las acciones y el comportamiento visible.

La preferencia `GroupPatients` se guarda como booleano opcional del esquema1 de `config/display.json`, mediante el guardado atómico y el fallback portable existentes. Alias/favoritos de accesos siguen en `recents.json`. Por aclaración explícita del usuario, el nombre del paciente se extrae del DICOM y puede personalizarse únicamente en Welcome: no se crean pacientes manuales ni se modifica el nombre en el estudio, el HUD, las pestañas o la exportación. Los nombres personalizados se guardan en `config/patient-aliases.json` (esquema1, máximo128 entradas/32KiB, nombres128bytes), con claves hash de identidad calificada o de origen separado. Los hashes son claves de búsqueda, no anonimización; los nombres personalizados siguen siendo datos privados. Dejar el campo vacío recupera el nombre DICOM. No se guardan automáticamente nombres originales, identificadores clínicos ni miniaturas, y el nombre visible nunca se utiliza para agrupar.

Bienvenida lee metadatos de los orígenes del historial autorizado para buscar, ordenar y agrupar. La lista solicita píxeles sólo para las filas visibles. Se usa un worker, sin escanear el disco global ni decodificar todo el estudio. La inspección de cada origen se detiene después de4096 entradas visitadas y no lo agrupa como identidad confirmada si la lectura es parcial. La apertura normal conserva sus límites de seguridad y su escaneo completo progresivo. Sólo se decodifica una imagen representativa; caché de hasta16 miniaturas grises64² (64KiB de píxeles, además de objetos/metadatos y referencias de filas visibles). Si falta o se desaloja una miniatura se muestra un icono genérico. Se cancelan los previews pendientes al abrir un estudio; los datos de registros quitados se liberan. No hay polling ni trabajo continuo en reposo.
