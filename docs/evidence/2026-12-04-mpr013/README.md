# MPR-013 · Confirmación de una reconstrucción aproximada

Se probó en Fedora 45 x86_64 con Xvfb y escala Fyne 1, sin emulación de CPU. Se eliminó un corte de una copia del fantoma sintético de 64 cortes. El aviso mostró 1,181 mm de desviación para una tolerancia de 0,01219 mm. **Cerrar MPR** devolvió el visor original. Al repetir la apertura y pulsar **Continuar**, aparecieron los tres paneles y el aviso de vista aproximada. MPR 3D mostró el mismo aviso en la proyección. La ruta de caché MPR de ese perfil quedó sin crear.

La regresión de integración usa tres DICOM sintéticos con una separación media de 1,875 mm. Comprueba que se espera el consentimiento, que el cambio de idioma conserva un aviso comprensible, que las dos vistas reutilizan el volumen aceptado y que la caché permanece vacía. Las pruebas previas conservan los rechazos de geometría ausente, posiciones duplicadas y pilas oblicuas o con inclinación.

Pasaron la suite de Go y vet con `ci no_animations`, la repetición con Fyne en el contenedor, el detector de carreras focal y tres pruebas MPR de Windows 386 bajo Wine. Se compilaron Linux amd64 y Windows 386/amd64 y se comprobaron ocho hashes. El paquete Linux extraído en una ruta Unicode se abrió sin argumentos desde `/` y mostró los ocho grises de NATIVE8 al seleccionar su serie desde Mi biblioteca.
