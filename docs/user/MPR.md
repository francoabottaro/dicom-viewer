# MPR ortogonal · REQ-042

Seleccione la serie y elija **Ver → MPR 2D** o **Ver → MPR 3D**. Ambas acciones también están en la barra de herramientas y cada una abre su propia pestaña. Pulse la acción de un modo abierto para volver a su pestaña. Use la pestaña del paciente o **Imagen → Volver al visor original** para recuperar su corte, zoom, ventana y marcas. Si hay un escaneo o una reconstrucción en curso, el visor indica cuándo volver a elegir el modo.

Puede haber hasta dos pestañas MPR abiertas. Si muestran la misma serie y versión, comparten el volumen reconstruido y cada una conserva su posición y presentación. El botón **×** cancela el trabajo de esa pestaña y libera su referencia.

## MPR 2D

El layout `VIEWS_2x1_mpr` muestra AXIAL a la izquierda, CORONAL arriba a la derecha y SAGITAL abajo. Si la adquisición original es coronal o sagital, su plano ocupa el panel correspondiente. Los tres planos se normalizan al espacio anatómico LPS; la pestaña 2D mantiene la presentación original. No hay tira de miniaturas en MPR. El borde azul identifica el panel activo.

- La rueda recorre el plano bajo el cursor; las líneas de referencia se actualizan en los otros dos. Pulsar la imagen mueve la referencia común a ese punto.
- El eje X es azul RGB y el eje Y rojo RGB. Un recuadro verde RGB sin relleno de12×12 puntos de pantalla destaca su intersección y conserva su tamaño al cambiar el zoom.
- Junto al nombre de la pestaña MPR 2D activa, los botones Zoom simple y Zoom múltiple eligen el alcance. Zoom simple acerca el panel activo y Zoom múltiple acerca los tres. El modo seleccionado tiene borde azul. Use la herramienta Zoom arrastrando o Ctrl/Cmd + rueda sobre el panel. Múltiple es el predeterminado. Simple conserva una escala por plano y volver a múltiple adopta la escala del activo.
- Mover y Ventana y nivel mantienen la presentación compartida. Pan se representa en milímetros de paciente y se proyecta en cada plano. Cambiar de pestaña conserva el modo y las escalas MPR; Restaurar vuelve al centro/ajuste y modo múltiple. Ajustar a pantalla y Escala original recuperan el encuadre común de los tres sin cambiar el modo elegido.
- Inversión, rotación, volteos y **Imagen → LUT DICOM** se aplican a los tres paneles. Restaurar recupera el centro y la presentación inicial del volumen.
- El HUD conserva las cuatro esquinas, valores de modalidad bajo el cursor, orientación y reglas físicas. Los porcentajes de zoom expresan el tamaño del píxel de cada plano: pueden diferir con espaciado anisotrópico aunque la escala física sea idéntica en modo múltiple. En simple, HUD, reglas y referencias de cada panel usan su propia escala.
- Mediciones/anotaciones y exportación de originales se realizan desde 2D. Los derivados de caché no se agregan a la biblioteca ni a los paquetes normales.

## Vista ortogonal 3D experimental

Abra **MPR 3D** para ver la proyección isométrica de los tres cortes en su propia pestaña. Los deslizadores sitúan los planos axial, coronal y sagital, y cada casilla controla la visibilidad de su corte. La vista conserva el espaciado físico de la serie y usa una cámara fija. Puede aplicar presets, LUT e inversión en la proyección.

El flujo de deslizadores y visibilidad toma como referencia el [modo ortogonal 3D de la documentación de OsiriX en español](https://es.wikibooks.org/wiki/Documentaci%C3%B3n_en_l%C3%ADnea_de_OsiriX/Reconstrucci%C3%B3n_multi-planar_%28MPR%29).

## Geometría y límites

Se requieren al menos dos imágenes nativas monocromas de un frame y 8/16 bits, con el mismo estudio, serie, paciente, FrameOfReferenceUID, orientación, dimensiones y transformación de intensidad. Se leen ImageOrientationPatient, ImagePositionPatient y PixelSpacing reales. Los cortes se ordenan por posición física, sin usar InstanceNumber para inferir distancias. SliceThickness no sustituye la separación entre centros.

Se admiten adquisiciones axiales, coronales y sagitales alineadas con los ejes anatómicos, incluidos signos, permutaciones y rotaciones de 90°. Se construye un volumen LPS y se extraen filas/columnas sin interpolar las muestras. El aspecto usa el espaciado físico; el píxel no cuadrado genera un aviso y es compatible.

El paso se calcula dividiendo la distancia física entre el primer y último centro por la cantidad de intervalos. La reconstrucción exacta admite una tolerancia por intervalo y posición igual al mayor de 0,01 mm y 1 % del paso. La deriva lateral máxima es 0,01 mm.

Cuando la separación es irregular y la geometría restante es válida, el aviso indica la desviación medida y ofrece **Cerrar MPR** o **Continuar**. Continuar muestra los cortes existentes, ordenados por su posición y repartidos con la separación media. La vista queda identificada como **MPR aproximado** y las distancias se muestran como estimadas. El volumen queda en memoria durante la sesión y puede compartirse entre MPR 2D y MPR 3D para la misma versión de la serie. Cerrar la última pestaña aproximada libera ese volumen.

El visor rechaza orientación oblicua, gantry tilt declarado o desplazamiento lateral, posiciones duplicadas, geometría ausente y formatos heterogéneos. Los cortes de esas series se pueden revisar en el visor 2D original.

El volumen crudo admite hasta 256 MiB (128 MiB en Bajo consumo), 8192 muestras por eje/cortes y 32 MiB por imagen reconstruida. Son presupuestos de datos, no límites del RSS total: superficies de pantalla, imágenes 2D activas y librerías gráficas consumen memoria adicional. La operación usa los workers existentes, contexto cancelable, solicitudes de render reemplazables y publicación conjunta de los tres frames con `fyne.Do`. No hay reproducción ni timers continuos.

La geometría sigue el [Image Plane Module de DICOM PS3.3](https://dicom.nema.org/medical/dicom/current/output/chtml/part03/sect_c.7.6.2.html). Las dos series derivadas se guardan como Secondary Capture con Image Plane/Frame of Reference, módulos contemplados en el [SC IOD de PS3.3 2026c](https://dicom.nema.org/medical/dicom/2026c/output/chtml/part03/sect_A.8.html). Tienen UID nuevos de serie/instancia, mismo Study/FrameOfReferenceUID, `DERIVED\SECONDARY\MPR`, descripción original con sufijo `[MPR]`, orientación/posición/espaciado/instancia derivados y muestras nativas con rescale/LUT/padding conservados. El grosor de un plano derivado es su paso; el plano de adquisición conserva su grosor nominal. El validador dicom3tools de noviembre de 2026 aceptó los derivados coronales y sagitales del fantoma. Laterality conserva L o R cuando toda la pila aporta el mismo valor. Si se desconoce, queda vacío. Image Orientation (Patient) e Image Position (Patient) conservan la geometría de cada plano. [Validación de MPR-010](../evidence/2026-12-03-board-followup/README.md).

## Caché y privacidad

Por solicitud explícita de REQ-042 se usa `os.UserCacheDir()/dicom-viewer/mpr-v1`, fuera de la carpeta portable. Se crea únicamente al solicitar MPR y necesita escritura disponible. No se usa como biblioteca.

Cada entrada conserva el volumen crudo, las dos series derivadas y metadatos identificables del estudio. No está cifrada. Directorios privados 0700 y archivos 0600 en sistemas POSIX; Windows aplica sus permisos/ACL de usuario. Cerrar una pestaña libera memoria, pero conserva su entrada de disco para reutilizarla. No hay cuota ni limpieza automática de entradas antiguas: con la aplicación cerrada puede eliminarse únicamente este directorio de caché para liberar espacio.

La clave incluye versión del algoritmo, identidad/versiones de los originales y sus metadatos. En archivos se usa tamaño/fecha/ruta/UID y en ZIP además CRC; no se releen todos los originales para calcular hashes al escanear. Sustituir bytes manteniendo exactamente esos atributos puede pasar inadvertido, como en el visor 2D. Un cambio descubierto invalida la pestaña MPR anterior y una nueva apertura reconstruye la serie.

Se verifica SHA-256 del manifiesto, volumen y archivos derivados antes de reutilizar una entrada. La construcción usa staging y publicación por rename; error/cancelación retira la salida parcial. Un cierre forzoso puede dejar un `.build-*` sin publicar, que no se reutiliza. La verificación detecta corrupción accidental; no autentica datos ante un actor que pueda modificar archivos y hashes. Los originales siempre se abren en lectura.

## Módulos y evidencia

`internal/domain/mpr` contiene geometría, volumen y presentación. `internal/infra/cache/mprcache` administra la caché y escribe derivados DICOM. `internal/ui/home/mpr` contiene pestañas, paneles y referencias y reutiliza el HUD de `internal/ui/home/viewer2d/hud`. La integración con la ventana se coordina en `internal/ui/home/shell`. Las muestras reconstruidas se separan de los rasters de presentación; cambiar ventana/inversión no modifica el volumen.

Pruebas REQ-042: `TestOrthogonalResampling`, `TestRotatedInput`, `TestGeometryRejections`, `TestDerivedLUTsAndUnsignedPixels`, `TestSharedPresentation`, `TestDerivedCache` y `TestMPRIntegration`. Cubren oráculos 3D, tres orientaciones/signos/rotación, intensidad y LUT, geometría inválida, metadatos releídos de archivos, corrupción/versionado/cancelación y pestaña 2D intacta. La evidencia de ejecución y plataformas está en [TESTING.md](../development/TESTING.md).

## Propiedad de vistas · REQ-062/064

Cerrar la pestaña2D conserva la fuente si MPR la utiliza. Volver explícitamente a2D restaura su pestaña sin cerrar MPR. REQ-064: cerrar la última vista MPR cancela su build/render y libera el volumen derivado y sus imágenes; el catálogo y la caché acotada del estudio original permanecen disponibles en la sesión. No borra originales ni la caché derivada en disco. Una publicación cancelada no puede reabrir el estudio.
