# Portabilidad y almacenamiento

Excepción autorizada por REQ-042: las reconstrucciones [MPR](../user/MPR.md) se cachean bajo `os.UserCacheDir()/dicom-viewer/mpr-v1`, en el equipo actual. Esos datos médicos reconstruibles permanecen allí y no viajan con el ejecutable. Abrir MPR requiere escritura en la caché; un fallo se informa en su pestaña y conserva el visor 2D. La apertura normal de originales sigue siendo portable.

La aplicación busca studies/ junto al binario o al bundle .app. La opción --portable se mantiene como alias compatible. El proceso descubre únicamente la biblioteca configurada y las ubicaciones de apertura explícita. No hay vigilancia permanente del árbol ni índice de pacientes en disco.

La carpeta alternativa se guarda como referencia relativa al programa. Una selección en otra unidad Windows se mantiene en la sesión cuando no se puede expresar relativamente. Al mover el conjunto, la misma estructura permite abrir los estudios bajo la nueva letra. Si macOS usa App Translocation, elegir explícitamente la carpeta real desde Archivo. El programa mantiene las preferencias en memoria cuando falla la escritura. Fyne y el controlador gráfico pueden crear sus propios directorios de escritorio y cachés técnicas del sistema.

Los recientes y favoritos se guardan en config/recents.json. Sus referencias son relativas al ejecutable cuando se pueden expresar así. Los accesos a otro volumen usan rutas absolutas y requieren que esa ubicación siga disponible. Ante falta de permisos, el aviso indica que los cambios de recientes se conservan en memoria.

REQ-044 añade fallback privado de sesión para preferencias, importaciones y destino inicial de exportación cuando no se puede escribir. La biblioteca configurada se conserva y se descubre junto a las copias temporales. Los diálogos y un aviso explican que esas copias se eliminan al salir; no se guardan sus rutas en recientes. Para conservarlas, exportar a un destino permanente. La caché ZIP selectiva usa cache/ portable o un temporal protegido del sistema, sin depender de cwd. [Detalles, permisos, límites y cierre](SOURCES.md).

Las escrituras terminan en un nombre nuevo después de verificar SHA-256. Las temporales se crean en el mismo directorio de destino. El archivo .dicom-import.lock (directorio de exclusión) coordina importaciones y eliminaciones entre procesos. Tras un fallo de alimentación o desmontaje puede quedar un bloqueo o un directorio .dicom-stage-* oculto. Desconectar el proceso, comprobar la integridad y recuperar las copias necesarias antes de retirar residuos. El visor omite sus directorios de staging al catalogar y conserva los originales de origen.

## FAT32 y medios extraíbles

FAT32 permite hasta 4.294.967.295 bytes por archivo. Elegir carpetas para conjuntos que superen ese tamaño o utilizar otro sistema de archivos. La estimación de espacio es previa. El sistema de archivos puede rechazar una escritura posterior. Se informa del error y se evita publicar una salida parcial. USB físico, sistemas de archivos remotos y cortes reales se consignan por separado en la matriz.

## Paquetes, permisos y limpieza

Los paquetes generados contienen sólo objetos seleccionados, un visor local y README de versión. En Linux/macOS usar un extractor que conserve permisos. La comprobación de identidad y arquitectura del binario usa la información Go del proyecto. Para establecer procedencia, contrastar el SHA-256 con una distribución de confianza. La firma y notarización pública de macOS requieren credenciales del distribuidor.

El comando de limpieza de desarrollo retira los binarios y perfiles conocidos. La lista SHA-256 incluye únicamente archivos de distribución. Ambas operaciones se probaron con una biblioteca sintética junto a un binario de desarrollo para comprobar que sus estudios quedaban fuera.

Se abrieron los dos ZIP de muestra después de extraerlos en rutas Unicode, con un directorio de ejecución distinto. En Debian el paquete Linux se ejecutó sin red y desde un montaje de sólo lectura. El paquete x86 abrió el original de cuatro columnas por dos filas desde Mi biblioteca bajo Wine. En unidades Windows que permiten abrir el ejecutable pero fallan al obtener su nombre físico, el visor conserva la ruta absoluta verificada del archivo regular.

En Linux se verificó el paquete descomprimido sobre FAT32 en una máquina virtual sin red, con cambio de punto de montaje y usuario sin privilegios. Si el medio se llena después de empezar, el visor conserva los originales y comunica la falta de espacio. La retirada de un USB virtual durante una exportación dejó el destino final sin publicar. [Validación y alcance](../evidence/2026-11-29-fat32.md).

## Evidencia y alcance

El ensayo histórico de FAT32 cubrió importación/exportación, volumen lleno, límite por archivo, traslado/sólo lectura y retirada de USB virtual con originales sintéticos verificados. El entorno, los resultados y los comandos de repetición se conservan en [informe FAT32 del 29-11-2026](../evidence/2026-11-29-fat32.md). No equivale a una validación de USB físico ni de Windows nativo. La matriz vigente de pendientes está en [compatibilidad y limitaciones](COMPATIBILITY.md).
