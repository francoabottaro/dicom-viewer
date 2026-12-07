# MAINT-007 · Separación de capas y flujos

La refactorización del 4 de diciembre de 2026 conserva el lector y la presentación DICOM, los flujos de Bienvenida e Inicio y la persistencia de la biblioteca. El caso de prueba guarda el alcance de REQ-012–017, REQ-020–024, REQ-027–054, REQ-059 y REQ-063–073. [Arquitectura](../../development/ARCHITECTURE.md).

## Resultados

| Verificación | Resultado observado |
|---|---|
| Dependencias | `TestLayerDependencies` pasa y la compilación acepta el grafo acíclico. Las 186 declaraciones previas de pruebas, benchmarks y fuzz siguen presentes. |
| Integración | Suite Go sin caché y vet con `ci no_animations`, detector de carreras de la suite completa, suite con Fyne en el contenedor de desarrollo y 17 pruebas de scripts correctas. |
| Datos y render | Diccionarios ES/EN y recursos de presets y LUT idénticos byte a byte. La CR pública conserva los SHA-256 esperados de muestras nativas y grises. Pasan los casos de cabeceras corta y larga. |
| Biblioteca | pydicom 3.0.2 en Python con `-O` verificó el DICOMDIR recién generado, la jerarquía, los UID, las referencias internas y los SHA-256 de los dos originales. |
| Fuzz | 55.145 ejecuciones del lector DICOM y 652.257 del directorio ZIP en dos ensayos de diez segundos. Ambos terminaron correctamente. |
| Compilaciones | Linux amd64, Windows 386 y Windows amd64 con Go 1.27.4 en el contenedor Linux de desarrollo. Se auditaron los tres ejecutables y se verificaron ocho SHA-256 que incluyen los dos paquetes de muestra. |
| Windows 386 bajo Wine | Pasaron siete regresiones seleccionadas de arranque, presentación, MPR, biblioteca, importación temporal, interacción clínica y atributos ocultos. |
| Portabilidad | En Fedora 45 x86_64 se abrieron ambos paquetes extraídos en rutas Unicode, desde `/` y sin argumentos. Se seleccionó desde Mi biblioteca y el área clínica coincidió con los ocho grises NATIVE8 `[0,0,20,64,143,144,236,255]` en Linux y Windows 386 bajo Wine 11.22. Se usó Xvfb con escala Fyne 1 y sin emulación de CPU. |

Al repetir las pruebas gráficas se asignó un display Xvfb distinto a cada proceso para evitar la colisión de las ejecuciones paralelas. Se inicializó el prefijo Wine de prueba en su propio display antes de abrir el paquete. Las verificaciones finales usaron los ZIP generados para este cambio. Los binarios y capturas de prueba quedaron en el espacio temporal de trabajo.

La validación nativa de Windows y macOS, las pruebas de medios físicos y las metas de rendimiento mantienen sus tareas abiertas en el [tablero](../../../boards.md).
