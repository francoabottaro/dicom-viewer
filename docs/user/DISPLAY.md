# Presentación, presets y LUT · REQ-047–054

El visor conserva las muestras originales8/12/16bits y comparte `imaging` entre2D, miniaturas y MPR. No convierte los archivos al cambiar la presentación. La exportación convencional sigue copiando originales y Transfer Syntax sin pasar por este motor.

## Uso

REQ-072 deja tres grupos en la barra del visor y ubica el selector de idioma en Bienvenida. UI-069 fija el tema oscuro para toda la aplicación. Los grupos reúnen archivos/presets, controles de imagen/LUT y herramientas de análisis/vista. El botón Ajustes junto a Ventana y nivel reutiliza los ajustes de Imagen. El pie contiene únicamente Mover, zoom y estado. El deslizador usa una escala logarítmica relativa al encuadre ajustado (0,025–64); el porcentaje mostrado es la escala efectiva de píxeles, igual que el HUD, y puede diferir del factor relativo. Los botones de disminuir/aumentar conservan pan y W/L. En MPR actúa sobre el plano activo o los tres según los botones Zoom simple y Zoom múltiple junto al nombre.

La barra incluye el selector de preset, Ventana y nivel, Invertir y Restaurar. El resto de herramientas conserva el desplazamiento horizontal cuando no cabe. El selector lista ventanas DICOM con sus nombres, tablas VOI DICOM, Contraste automático, Rango dinámico completo, presets de modalidad y Manual, en ese orden. Al abrir se prioriza la primera ventana válida del fabricante; si no existe se usa su VOI, o el automático cuando no hay ninguno. Cambiar WW/WC por arrastre o **Imagen → Valores WW / WC…** selecciona Manual. El HUD muestra WW/WC efectivos, o el nombre de la tabla cuando está activa una VOI.

**Imagen / Ajustes** separa ventana/contraste, LUT/escala y sincronización/controles mediante divisores. LUT y VOI LUT Function siempre están disponibles; **Opciones avanzadas** contiene Invertir índice LUT y Ver rampa LUT. REQ-068 sustituye el antiguo toggle que escondía estas opciones. No añade un panel permanente. **Presentación DICOM original** restablece intensidad, LUT e inversión conservando el encuadre. **Restaurar** recupera también la geometría; en MPR recupera el zoom múltiple. La presentación de un estudio es temporal y al elegir otro paciente/serie se inicia desde su DICOM.

Los presets CT iniciales son Cerebro110/35, Abdomen320/50, Mediastino400/80, Hueso2000/350, Pulmón1500/−500 y MIP380/120 (WW/WC). Son preferencias editables, no parámetros clínicos universales. **MIP sólo nombra una ventana; no realiza una proyección MIP.** No aparecen en CR/DX/MG/MR u otras modalidades salvo presets que el usuario configure expresamente para ellas. Los valores coinciden con el [catálogo de Weasis3.0.4](https://raw.githubusercontent.com/nroduit/Weasis/3.0.4/weasis-distributions/resources/presets.xml) solicitado como referencia; no se incorpora su código Java/OpenCV.

## Pipeline verificable

1. `dicom` valida Part10, sintaxis, dimensiones, longitud y representación antes de reservar muestras. Se conservan las palabras asignadas; `imaging.Sample` interpreta BitsStored/HighBit y signo sin convertir todo16bits a int16.
2. Modality LUT y rescale son alternativas. El lector rechaza su presencia simultánea ambigua; la tabla tiene precedencia sólo en el modelo interno ya validado, sin encadenarlos. El valor bajo el cursor se obtiene antes de VOI/presentación. HU se muestra únicamente cuando RescaleType o ModalityLUTType lo declara. [PS3.3 C.11.1](https://dicom.nema.org/medical/dicom/current/output/chtml/part03/sect_C.11.html).
3. Se elige una ventana o una VOI explícita. LINEAR usa el desplazamiento de medio punto y WW−1; WW=1 es un umbral sin división. LINEAR_EXACT usa WW directamente; SIGMOID usa la función logística. LINEAR exige WW≥1; las otras WW>0. Funciones desconocidas, NaN/Inf y entradas fuera de límites no se representan silenciosamente. Las parejas válidas y sus explicaciones se conservan, hasta32; hasta16 tablas VOI. [PS3.3 C.11.2](https://dicom.nema.org/medical/dicom/current/output/chtml/part03/sect_C.11.2.html).
4. La salida VOI se escala al dominio de Presentation LUT y a sus P-Values, o se usa su Shape. Shape explícita resuelve la polaridad; MONOCHROME1 no se suma como otra inversión redundante. Presentation LUT Sequence y Shape simultáneas se rechazan. La inversión manual actúa una vez sobre el resultado. [PS3.3 C.11.6](https://dicom.nema.org/medical/dicom/current/output/chtml/part03/sect_C.11.6.html).
5. La cuantificación a8bits sucede al final de las transformaciones escalares. El pseudocolor aplica256 RGB sobre esos índices; invertir la tabla cambia el índice, sin complementar R/G/B. Padding se mantiene negro independientemente de la primera entrada RGB. El fondo del viewport sigue negro.

La modificación manual de WW/WC sustituye los parámetros de la etapa VOI; no aplica contraste nuevamente sobre una imagen8bits ya reducida. La función original se mantiene al iniciar el gesto, salvo elección explícita de otra. El sentido del gesto de nivel es una preferencia independiente de ambas inversiones.

El adaptador lee descriptores de tres palabras también cuando godicom resuelve US/SS implícito y deja los valores tipados sin RawValue. Para VOI, el signo del primer índice sigue el dominio de modalidad. Modality/VOI admiten entradas8/16bits; Presentation8–16bits y primer índice0. Los headers se limitan a4MiB y las multiplicidades se comprueban antes de crear arrays.

## Automático y cachés

Contraste automático obtiene percentiles1%/99% en unidades de modalidad, excluyendo Pixel Padding. Con menos de100 muestras no descarta colas. Rango completo utiliza mínimo/máximo sin recorte. Un histograma entero temporal y bins ordenados permiten también rescale negativo o LUT de modalidad no monótona. Se conservan dos ventanas, no el histograma. Cada imagen inmutable reutiliza ese resultado; el automático seleccionado queda fijado durante la navegación de su serie para evitar bombeo de contraste. Puede volver a elegirlo para recalcular desde la imagen actual.

MPR calcula el automático sobre los voxeles del volumen, una vez por volumen abierto. Su ventana/preset/LUT/inversión se comparte entre los tres planos, conservando el selector de zoom simple/múltiple. Las referencias RGB, HUD, reglas y muestras reconstruidas siguen siendo independientes de los colores de presentación. Los derivados conservan ventanas y VOI alternativas.

`Engine` guarda tablas inmutables por contenido en una LRU con mutex:2MiB en64bits,512KiB en32bits y128KiB en Bajo consumo. La clave incluye dominio/signo/HighBit, rescale, modalidad/padding, polaridad/presentación, VOI seleccionada, función, WW/WC e inversión. La tabla RGBA añade todos los colores y el orden del índice; cambiar los valores de una LUT invalida la clave aunque su puntero o nombre no cambie. No se incluyen identidades de pacientes. Las referencias activas pueden sobrevivir a la evicción hasta terminar un render.

Gris usa una tabla uint8 y una superficie de un byte por píxel. El color usa tabla RGBA y cuatro bytes por píxel. Se comparte el recorrido geométrico y no hay interfaz, asignación o goroutine por píxel. El máximo previo de32millones de píxeles de superficie implica hasta128MiB para RGBA, además de fuentes, GPU y superficies anteriores. Las cachés de imágenes contabilizan también sus arrays LUT/presets, no sólo Pixel Data.

Los workers y generaciones existentes sustituyen trabajos consecutivos, cancelan los obsoletos y publican sólo el último resultado. La vista activa tiene prioridad de cola; MPR publica sus tres resultados juntos. `RenderInto` admite reutilizar un buffer de trabajo propio, pero la UI no modifica una imagen que Fyne aún pueda leer. La medición no justificó introducir previsualizaciones con menor resolución o buffers publicados mutables. [Benchmarks y recursos](../development/PERFORMANCE.md#motor-de-presentación-req-054).

## Configuración portable

Los recursos iniciales están embebidos y funcionan sin carpeta config. Los siguientes archivos son opcionales y se leen al arrancar. `config/display.json` contiene las preferencias generales:

```json
{
  "Version": 1,
  "Advanced": false,
  "LevelDirection": 1,
  "Sync": {"Width": false, "Center": false, "Preset": false,
           "LUT": false, "Invert": false, "Zoom": false,
           "Position": false, "Navigation": false},
  "Shortcuts": {"Invert": "I", "Restore": "R", "Window": "W", "Auto": "A"}
}
```

Atajos de una letra, mayúsculas, sin duplicados; vacío desactiva. F/M/O/P/Z están reservadas. Los campos de texto y los diálogos conservan sus entradas. La edición está en Imagen → Opciones avanzadas → Atajos y gesto de nivel. `LevelDirection` acepta1 o−1. Este archivo sólo guarda preferencias generales; no guarda WW/WC, LUT elegida, inversión, rutas o identificadores de estudios. Máximo8KiB; esquema inválido conserva valores iniciales y avisa.

```json
{"Version":1,"Presets":[
  {"Name":"Cerebro","Modality":"CT","WW":110,"WC":35,"Function":"LINEAR"}
]}
```

`config/presets.json` sustituye el catálogo adicional embebido, sin quitar ventanas/VOI del DICOM. Hasta64 presets,32KiB, nombres/modalidades válidos y ventanas finitas. Cambiarlo requiere reiniciar. Guardar preferencias usa temporal+sync+rename; el medio no escribible conserva preferencias en memoria y en la sesión privada existente, con aviso de no persistencia. No se escribe la presentación de un paciente en estos archivos.

`config/luts/Nombre.lut` o `.txt` contiene exactamente256 filas, cada una `R G B` decimal0–255. Máximo8KiB por archivo,32 tablas adicionales y64 entradas en el directorio. Se rechazan entradas especiales/enlaces, nombres duplicados incluyendo caso/NFC y los nombres reservados. Una tabla incorrecta se omite con error visible, sin sustituirla por colores aproximados. Las tablas integradas Gray/Hot Iron/Fire/Ice/Rainbow fueron creadas mediante anclas propias de este repositorio; no redistribuyen tablas de Weasis ni de terceros. Default y Gray son equivalentes para el monocromo soportado, conservando la polaridad DICOM; no son PALETTE COLOR DICOM.

## Sincronización y límites

Todas las opciones de sincronización2D están desactivadas inicialmente. El diálogo permite WW, WC, preset, LUT/índice, inversión, zoom, posición y corte por separado. Se exige mismo estudio/paciente conocido/modalidad/unidades. Sin unidades declaradas, rescale y LUT de modalidad deben coincidir. Los presets DICOM/VOI sólo se propagan si las alternativas coinciden. Geometría requiere imagen idéntica o FrameOfReference/orientación y matriz/espaciado/unidad compatibles; los cortes se sincronizan por UID dentro de la misma serie y origen de cada vista. No se extrapola entre series registradas desconocidas ni se crea un ciclo de eventos. Las ventanas independientes no intercambian estado.

Las funciones RGB/YBR/PALETTE COLOR intrínsecas, multiframe/Enhanced/per-frame, códecs encapsulados, GSPS, calibración GSDF de pantalla y extensiones LOG/LOG_INV/SIGMOID_NORM no tienen representación validada. Sus objetos compatibles con catalogación siguen siendo sólo de copia. No se aplica este pipeline monocromo a ellos. Los ensayos sintéticos con pydicom y las pruebas en Wine se registran por separado de las pruebas nativas de Windows y macOS. [Pruebas](../development/TESTING.md), [matriz DICOM](../reference/DICOM_SUPPORT.md).
