# Comparación con Weasis 4.8.1 desde RPM · QA-005

Se comprobó que el SHA-256 del RPM local coincide con el del archivo publicado por el proyecto Weasis. El RPM x86-64 pesa 58.396.203 bytes e incluye su propio runtime Java. Se extrajo en un directorio temporal y se ejecutó como usuario normal, con un perfil nuevo por arranque. Se usó el mismo estudio local de 9 series y 1.164 cortes de QA-004 en un espacio de red aislado. La evidencia contiene métricas agregadas. [Publicación de Weasis 4.8.1](https://github.com/nroduit/Weasis/releases/tag/v4.8.1), [comparación anterior](../2026-12-07-qa004/README.md).

## Método

Tres arranques por aplicación, intercalados en la misma máquina, con Linux amd64, Xvfb, Mesa por software y ventanas de 960 × 640. Ambos visores reciben por argumento la ruta a la misma carpeta DICOM. La automatización pulsa «I accept» en el aviso de primer inicio de Weasis antes de registrar la primera imagen utilizable. Tras el primer cuadro con textura se esperan seis segundos y se observa durante tres segundos el contador de CPU antes de leer el RSS del proceso. Se inyectan diez eventos de rueda y se mide cuánto tarda en detectarse un cambio en los píxeles del área de imagen. La caché de archivos del sistema operativo queda en su estado normal. Las cifras de Weasis 3.0.4 provienen de QA-004, una tanda anterior con el mismo estudio y equipo. [Comando de apertura local de Weasis](https://weasis.org/en/basics/commands/?v=4.8).

## Resultados

| Medida | Go/Fyne | Weasis 4.8.1 | Weasis 3.0.4 (QA-004) |
|---|---:|---:|---:|
| Ventana visible, mediana | 0,47 s | 12,59 s | 3,13 s |
| Primera imagen visible, mediana | 1,22 s | 20,95 s | 4,65 s |
| RSS del proceso, mediana | 235 MiB | 2.647 MiB | 348 MiB |
| Rueda, mediana de las medianas por arranque | 81,4 ms | 108,3 ms | 58,4 ms |
| Rueda, evento más lento observado | 318,6 ms | 366,6 ms | 111,2 ms |

Los dos visores respondieron a 30 giros de rueda cada uno. Las medianas de rueda por arranque se solaparon (70,7–135,6 ms en Go y 78,5–149,2 ms en Weasis 4.8.1). La primera imagen apareció entre 1,19 y 1,79 s en Go y entre 19,50 y 23,73 s en Weasis 4.8.1. El RSS de Weasis 4.8.1 varió entre 1,49 y 2,62 GiB. El RSS incluye memoria nativa y compartida del proceso completo, y se midió con la configuración por defecto de cada aplicación. El máximo de rueda es el más lento de 30 eventos, con resolución dada por el muestreo de pantalla. [Datos de las seis ejecuciones](mediciones.json).

## Funciones comparadas

El visor Go/Fyne ofrece un flujo de biblioteca local y distribución de un ZIP que incluye visor y originales, junto con ventana/nivel, paletas, marcas por corte, MPR ortogonal y una proyección de los tres planos en 3D. Weasis 4.8.1 amplía los flujos de visualización y trabajo con MPR oblicua, MIP de espesor ajustable, herramientas ROI, exportación de series reconstruidas e integración PACS/DICOMweb. Las pruebas cronometradas corresponden a apertura y navegación 2D. En la prueba sintética de arranque, Weasis detectó llvmpipe y deshabilitó la aceleración 3D, por lo que el entorno queda fuera de una comparación de renderizado volumétrico. [Funciones de Weasis 4.8](https://weasis.org/en/features/?v=4.8), [reconstrucción MPR de Weasis](https://weasis.org/en/tutorials/mpr/index.html?v=4.8), [MPR del proyecto](../../user/MPR.md).
