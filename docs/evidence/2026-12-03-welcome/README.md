# Welcome compacto · UI-025 / REQ-072

Fecha 2026-12-03. Fedora Linux 45 x86_64, Fyne v2, X11 en Xvfb a escala 1 y sin emulación de CPU. Las compilaciones nativas de Linux se ejecutaron en un contenedor del mismo equipo con las bibliotecas gráficas de desarrollo.

| Comprobación | Resultado |
|---|---|
| `go build ./...` en el contenedor | Correcto |
| `go test -tags 'ci no_animations' ./...` y `go vet -tags 'ci no_animations' ./...` | Correctos |
| `go test -race -tags 'ci no_animations' ./...` | Correcto |
| `python -m unittest discover -s scripts/tests` | 17 pruebas correctas |
| Welcome de 820 × 460 con siete accesos y cuatro pacientes sintéticos | Tema oscuro y claro, idioma ES/EN, filtro, favorito y scroll dentro de la ventana |
| Activar carpeta, ZIP y reciente desde Welcome | Las tres rutas llegaron al visor de 960 × 640 con los ocho grises de referencia |
| Paquete Linux x64, extraído en una ruta Unicode y abierto sin argumentos | NATIVE8 seleccionado desde Mi biblioteca mediante `scripts/qa/smoke-library.sh` |

La prueba de archivo ZIP activó `Abrir ZIP` y abrió el archivo con doble clic en el selector. La prueba de recientes buscó `MR ZIP`, guardó el favorito y abrió la fila con un clic. Los píxeles de NATIVE8 coincidieron con `[0, 0, 20, 64, 143, 144, 236, 255]`.

Las regresiones ejercitan los cuatro órdenes, búsqueda cruzada, contadores filtrados, agrupación por identidad DICOM, colapso, cancelación de borrado y persistencia de alias, favoritos, eliminaciones, idioma y tema. La eliminación de paciente incluye estudios fuera del filtro. Para fuentes con varios estudios o identidad incierta se usa el acceso a la fuente que conserva el historial portable.

La lista virtual de Fyne aporta su propio scroll. La búsqueda usa metadatos de recientes y la decodificación de miniaturas se limita a filas visibles. Cambiar idioma conserva el formulario de búsqueda y la opción de orden. En el visor, Archivo → Inicio vuelve a ofrecer tema e idioma.

La verificación gráfica de este cambio se hizo en Linux. Las comprobaciones nativas de Windows y macOS del tablero se mantienen pendientes.


## Ajuste visual posterior

Se revisó el aspecto en el mismo entorno con siete accesos y cuatro pacientes sintéticos. La ventana final mide 680 × 470. Se comprobó el encabezado segmentado, las barras separadas por líneas, los filtros con iconos, las cabeceras plegadas y las miniaturas cuadradas. La primera cabecera deja sus dos estudios visibles. El cambio de ES a EN y de oscuro a claro se comprobó en vivo.

El binario final repitió la compilación nativa, la suite, vet y el detector de carreras en Welcome/Desktop. Las 17 pruebas Python pasaron. Abrir carpeta, Abrir ZIP y abrir un reciente volvieron a mostrar NATIVE8 con los ocho grises de referencia. El paquete Linux final se descomprimió en ruta Unicode, se abrió sin argumentos y mostró NATIVE8 al elegir la serie desde Mi biblioteca. La misma compilación abrió Bienvenida en el escritorio del usuario con 680 × 470 unidades de cliente.


## Réplica de la referencia restaurada

Se inspeccionó la copia que el usuario volvió a colocar en el proyecto. Se ajustó el área cliente a 674 × 462 y se compararon en Xvfb de Linux el encabezado con subtítulo, las barras, las cabeceras con chevrón y distintivo, la densidad de las filas y el pie. Con tres pacientes y cinco estudios sintéticos, el segundo grupo se desplegó haciendo clic en su distintivo, con dos miniaturas visibles. Se comprobó también el cambio al tema claro y al inglés.

Ctrl+F enfocó la búsqueda y permitió abrir por clic un acceso filtrado a ZIP. Se practicaron además las aperturas con los botones de carpeta y ZIP, con los ocho grises de NATIVE8. Compilar, suite, vet, race de Welcome y Desktop y prueba portable fueron correctos. La comprobación inicial de scripts encontró una carrera del test histórico al leer `/proc` tras salir un proceso. La repetición resultó en 17 pruebas correctas. La compilación Linux actualizada se abrió en el escritorio del usuario.

## Corrección visual y distribución habitual · UI-026 / REQ-072

El 4 de diciembre se comprobó que la réplica anterior se había instalado en `dist/welcome-linux-amd64`, mientras el ejecutable habitual `dist/linux-amd64` y los paquetes todavía correspondían a una compilación anterior. Se ajustaron la cruz azul de cabecera, los anchos de los filtros y los distintivos, y se incorporó el atajo de búsqueda al pie. El marco y sus botones dependen del escritorio.

Se comparó el área cliente completa de 674 × 462 en Xvfb de 1440 × 1000 y escala 1, en oscuro y claro, con tres pacientes y cinco estudios sintéticos. Se comprobó el cambio a inglés, Ctrl+F y la apertura por carpeta, ZIP y reciente. Los tres flujos y el paquete Linux x64 extraído en ruta Unicode mostraron los ocho grises de NATIVE8. El paquete se abrió sin argumentos y el estudio se seleccionó desde Mi biblioteca. Fedora Linux 45 x86_64, sin emulación de CPU.

Pasaron la suite Go, vet y las 17 pruebas de scripts. Se recompilaron y auditaron Linux x64, Windows x86 y Windows x64. Se generaron dos ZIP de muestra y se verificaron los ocho SHA-256 de la distribución instalada. Los dos ejecutables Linux de Bienvenida coinciden byte por byte. Se inició la ruta habitual del visor en la sesión gráfica del usuario. Windows se comprobó por compilación, auditoría y generación de paquete.

## Tipografía y logo · UI-030 / REQ-072

El 4 de diciembre se comprobó el logo del visor junto al título y la legibilidad de botones, filtros, nombres, metadatos y pie. Se usaron cinco estudios sintéticos repartidos en tres pacientes, con la primera cabecera desplegada. Se revisó el área de cliente de 674 × 462 en español con tema claro y en inglés con tema oscuro, en Fedora Linux 45 x86_64, Xvfb de 1440 × 1000, escala 1, sin emulación.

Pasaron la suite Go, vet y la prueba portable. El ZIP de muestra Linux se extrajo en una ruta Unicode y se abrió sin argumentos. NATIVE8 mostró los ocho grises de referencia al seleccionarlo desde Mi biblioteca. Se publicaron las compilaciones auditadas de Linux x64, Windows x86 y Windows x64 y se comprobaron los ocho SHA-256. La ejecución nativa de Windows queda pendiente.
