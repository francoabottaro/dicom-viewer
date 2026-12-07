# Lectura y fidelidad DICOM

| Contenido | Estado |
|---|---|
| Part 10, Implicit y Explicit VR Little Endian, MONOCHROME1/2, 8 o 16 bits, un frame | Lectura de muestras nativas, signo, Bits Stored/High Bit, rescale, ventana, padding y aspecto. Pruebas sintéticas con valores esperados de pydicom. |
| LUT de modalidad, VOI y presentación | Descriptor de tres palabras también US/SS implícito; Modality/VOI8/16bits y Presentation8–16bits/primer índice0. Ventanas múltiples y hasta16 VOI seleccionables con explicación. Modalidad y rescale excluyentes; Shape y secuencia de presentación excluyentes. Referencias numéricas y archivos Part10/pydicom. |
| Presentación | LINEAR, LINEAR_EXACT y SIGMOID validados, inversión manual única, automático/rango completo sin padding, CT por modalidad y pseudocolor RGB opcional. Superficie gris8bits o RGBA después del pipeline de precisión original. [Motor, presets, límites y preferencias](../user/DISPLAY.md). |
| RGB, YBR y PALETTE COLOR intrínsecos; multiframe/Enhanced | Sin representación validada. Se mantienen como objetos sólo de copia cuando se pueden catalogar; nunca se les aplica automáticamente el pipeline monocromo. Pseudocolor de usuario no equivale a PALETTE COLOR del DICOM. |
| MPR ortogonal (REQ-042) | Pilas monocromas nativas de un frame, alineadas con ejes anatómicos y geometría explícita homogénea. Extracción sin interpolación, aspecto físico y LUT originales. Rechaza oblicuas/tilt/irregularidad. [Geometría, derivados SC, presupuestos y caché](../user/MPR.md). No amplía el soporte de códecs ni multiframe. |
| Otras imágenes y objetos | Un objeto reconocido puede catalogarse para copia sin representación. Las transferencias encapsuladas JPEG/JPEG-LS/JPEG 2000, RLE y Big Endian carecen de decodificación validada en este visor. |
| Deflated Explicit VR Little Endian | Catalogación mediante prefijo descomprimido acotado y copia íntegra del original. Se probó la reexportación de un objeto generado por pydicom. |
| Datos crudos sin Part 10 o transferencias privadas desconocidas | Lectura pendiente. |
| Estudios de medios | DICOMDIR de entrada se usa para localizar objetos. En ZIP se revisan referencias y se catalogan los miembros DICOM del contenedor. |
| DICOMDIR de salida | godicom genera registros nuevos y offsets para la selección. Se comprobaron dos instancias CR sintéticas con pydicom FileSet. dicom3tools verificó el directorio y el tipo US de RecordInUseFlag. Otros perfiles de medios necesitan validación específica. |

Se comprueban tamaños y dimensiones antes de reservar píxeles. Límite de metadatos por objeto 4 MiB. Límite de datos nativos por imagen 32 MiB. Los datos fuera de la capacidad del visor se comunican en la interfaz. Las unidades de longitud identifican calibración documentada, detector, calibración sin confirmar o píxeles. Las marcas se anclan a las coordenadas de la imagen.

La prueba con la muestra CR pública de 1760 × 2140 compara con pydicom tanto el SHA-256 de los datos nativos como el de los 3.766.400 grises después de aplicar ventana e inversión MONOCHROME1. Otros dos archivos sintéticos cubren secuencias e ítems de longitud indefinida delante de Pixel Data con cabeceras cortas y largas. Se verifica la copia byte por byte al exportarlos a ZIP y reimportarlos.

La estructura y jerarquía del índice siguen las definiciones de directorio y servicio de archivos. La conformidad con un perfil para un medio físico requiere una validación adicional. [PS3.3, anexo F](https://dicom.nema.org/medical/dicom/current/output/chtml/part03/chapter_F.html), [PS3.10, capítulo 8](https://dicom.nema.org/medical/dicom/current/output/chtml/part10/chapter_8.html), [PS3.11](https://dicom.nema.org/medical/dicom/current/output/chtml/part11/PS3.11.html), [PS3.12](https://dicom.nema.org/medical/dicom/current/output/chtml/part12/PS3.12.html).
