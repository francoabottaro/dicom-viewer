# Comparación del visor local con Weasis 3.0.4 · QA-004

La referencia es Weasis 3.0.4, el visor incluido en la carpeta facilitada, y el ejecutable Linux amd64 del proyecto. Se usó el mismo conjunto local de 1.164 objetos DICOM en 9 series, todos de 512 × 512 y Explicit VR Little Endian. Total 615.342.166 bytes. Una lectura independiente de cabeceras obtuvo los recuentos 361, 361, 91, 68, 68, 67, 50, 49 y 49. El descubrimiento del proyecto comprobó 1.164 objetos visualizables y 9 grupos, con cero omitidos. [Versión de Weasis](https://github.com/nroduit/Weasis/releases/tag/3.0.4).

La prueba corrió con la red aislada. Se copiaron los ejecutables y los recursos del programa a un entorno privado de trabajo. Los DICOM se leyeron desde el destino original. La evidencia contiene agregados, sin imágenes, nombres ni identificadores de pacientes.

## Rendimiento observado

Tres arranques por visor, intercalados en el mismo Pentium G6405 con Fedora 45, NVMe, Linux amd64/Xvfb y cliente de 960 × 640. El visor Go usó Mesa por software. Weasis usó Java 8 instalado, con el límite de heap de 768 MiB de su lanzador original. La caché de archivos del SO quedó en su estado normal. Se midió el tiempo desde el lanzamiento hasta una ventana visible y hasta el primer cuadro con textura en el área central del visor. En Weasis la automatización aceptó el aviso de primer inicio en cada perfil aislado antes de contar el primer cuadro. Ese aviso bloqueó la rueda en una prueba preliminar. El RSS se leyó tras seis segundos de estabilización y tres segundos de observación de CPU. La rueda se midió desde la inyección del evento hasta detectar cambio de píxeles en el área central, diez veces por arranque. [Mediciones individuales](mediciones.json).

| Medida, mediana de tres | Visor Go/Fyne | Weasis 3.0.4 |
|---|---:|---:|
| Ventana visible | 0,38 s | 3,13 s |
| Primer cuadro visible del estudio | 0,97 s | 4,65 s |
| RSS del proceso, con el primer estudio abierto | 234 MiB | 348 MiB |
| Rueda, mediana de las medianas por arranque | 63,5 ms | 58,4 ms |
| Rueda, peor evento observado | 157,2 ms | 111,2 ms |
| CPU del proceso durante la muestra de tres segundos | 0,67 % de un núcleo | 0,00 % de un núcleo |

En este escenario el proyecto mostró el primer cuadro en aproximadamente una quinta parte del tiempo y usó un 33 % menos de RSS. Cada visor respondió a los 30 giros de rueda. Las medianas de Weasis por tanda variaron entre 33 y 85 ms, así que la diferencia de 5,1 ms entre medianas queda dentro de la variación observada. El máximo puntual fue mayor en Go. Los tiempos de arranque miden la primera imagen visible. El descubrimiento directo del catálogo en Go tomó 555 ms en una ejecución interna separada, sin equivalente medido en Java. La observación de CPU fue corta y un 0,00 % indica que el contador del proceso no avanzó durante ese intervalo.

## Opciones y alcance

| Área | Proyecto Go/Fyne | Weasis incluido |
|---|---|---|
| Flujo local | Ejecutable Linux de 34,8 MB sin JVM, biblioteca junto al visor, recientes y búsqueda. La barra prioriza los ajustes habituales del CT y un selector de pacientes y estudios. | Lanzador que depende de Java 8 en este paquete. Explorador con selección de paciente y estudio, paneles de herramientas y flujos DICOM adicionales. |
| CT nativo, presentación y comparación | Ventana/nivel, presets, LUT, zoom, paneles, sincronización 2D, MPR ortogonal y proyección 3D de los planos de corte. | Visor 2D con cine y herramientas de imagen y medición más amplias. |
| Medidas | Distancia, ángulo, flecha y texto, con conservación de marcas por corte durante la sesión. | Más tipos de gráficos y mediciones, además de exportación de gráficos de presentación. |
| Archivo y distribución | ZIP convencional con acceso selectivo a los miembros y copia verificada de originales. Paquete portable ZIP con el visor Linux o Windows y los objetos seleccionados. | Importación de ZIP mediante extracción temporal. Exportación local DICOM y DICOM ZIP, opción DICOMDIR y salida JPEG/PNG. |
| Integración y otros objetos | Trabajo local. El soporte de imagen validado se concentra en monocromo nativo de un frame. Los objetos admitidos sólo como archivos se conservan para copia. | El paquete incluye módulos de informe estructurado, señales, radioterapia y consulta/envío DICOM. |

La proyección 3D del proyecto muestra cortes en el espacio. La opción de preset «CT · MIP» es un ajuste de ventana, y el estudio puede contener series MIP ya reconstruidas. Este ensayo corresponde al paquete 3.0.4 y a un estudio CT nativo. [Soporte DICOM del proyecto](../../reference/DICOM_SUPPORT.md), [MPR del proyecto](../../user/MPR.md), [Importación Weasis 3.0.4](https://raw.githubusercontent.com/nroduit/Weasis/3.0.4/weasis-dicom/weasis-dicom-explorer/src/main/java/org/weasis/dicom/explorer/DicomZipImport.java), [Exportación Weasis 3.0.4](https://raw.githubusercontent.com/nroduit/Weasis/3.0.4/weasis-dicom/weasis-dicom-explorer/src/main/java/org/weasis/dicom/explorer/LocalExport.java), [Mediciones Weasis 3.0.4](https://raw.githubusercontent.com/nroduit/Weasis/3.0.4/weasis-core/weasis-core-ui/src/main/java/org/weasis/core/ui/editor/image/MeasureToolBar.java).

## Rendimiento pendiente del proyecto

La ejecución comparativa carga un único estudio. La auditoría sintética separada encontró reconstrucciones repetidas del explorador y aumento de memoria al recorrer cuatro vistas grandes. Son costes del proyecto que siguen abiertos y que esta prueba de arranque no cubre. [Auditoría QA-003](../2026-12-07-qa003/README.md).
