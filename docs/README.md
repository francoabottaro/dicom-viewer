# Documentación del visor

## Guías de uso · user/

- [Guía de uso en español](user/GUIDE.es.md) · [English user guide](user/GUIDE.en.md): bienvenida, recientes, nombres visibles, selector, herramientas, idioma, ayudas, tutoriales y mediciones.
- [Presentación DICOM, presets, contraste y LUT](user/DISPLAY.md).
- [MPR ortogonal y zoom simple/múltiple](user/MPR.md).

## Desarrollo · development/

- [Descripción del visor e inventario local de archivos](development/INVENTARIO.md).
- [Arquitectura y mapa de módulos](development/ARCHITECTURE.md).
- [Compilar y empaquetar](development/BUILD.md).
- [Catálogo y pruebas de scripts](development/SCRIPTS.md).
- [Mantenimiento y limpieza del repositorio](development/MAINTENANCE.md).
- [Pruebas y resultados observados](development/TESTING.md).
- [Rendimiento: métodos, condiciones y mediciones](development/PERFORMANCE.md).

## Referencia · reference/

- [Compatibilidad y limitaciones](reference/COMPATIBILITY.md): plataformas, auditorías, tamaños históricos y restricciones vigentes.
- [Portabilidad y almacenamiento](reference/PORTABILITY.md): biblioteca, medios extraíbles, FAT32, permisos y copias temporales.
- [Fuentes locales, ZIP, cachés e historial](reference/SOURCES.md).
- [Lectura y fidelidad DICOM](reference/DICOM_SUPPORT.md).
- [Seguridad y privacidad](reference/SECURITY.md).

## Evidencia · evidence/

- [Confirmación de MPR aproximado del 04-12-2026](evidence/2026-12-04-mpr013/README.md) · Aviso, cierre y reconstrucción en memoria.
- [Verificación de MPR del 04-12-2026](evidence/2026-12-04-mpr012/README.md) · Apertura desde la barra y el menú, navegación y rechazo de una pila irregular.
- [Capas y flujos de interfaz del 04-12-2026](evidence/2026-12-04-maint007/README.md) · Dependencias, regresiones y portabilidad.
- [Welcome compacto del 03-12-2026](evidence/2026-12-03-welcome/README.md) · Apertura de fuentes, aspecto y persistencia.

- [Informe FAT32 del 29-11-2026](evidence/2026-11-29-fat32.md): entorno, resultados y repetición de ensayos sobre una imagen desechable.
- [Mediciones históricas](evidence/benchmarks/README.md): registros TXT/CSV/JSON conservados sin modificar.
- [Optimización y continuidad del 02-12-2026](evidence/2026-12-02-opt001/README.md): comparación anterior/final, pruebas y límites observados.
- [Verificación del 03-12-2026](evidence/2026-12-03-qa001/README.md): suite, plataformas, portabilidad, recursos y hallazgos MPR.
- [Cierre de pendientes del 03-12-2026](evidence/2026-12-03-board-followup/README.md): MPR, KDE, DICOMDIR y segunda prueba de estrés.
- [Memoria y CPU en reposo del 03-12-2026](evidence/2026-12-03-resources/README.md): perfiles, repintados de Fyne y repetición del estrés.
- [Asignaciones al filtrar series del 03-12-2026](evidence/2026-12-03-series-search/README.md): regresión del SVG, benchmark de búsqueda y mediciones del proceso.
- [Perfil de memoria y copias por fila en MPR del 03-12-2026](evidence/2026-12-03-mpr-memory/README.md): límite de heap, benchmark de reconstrucción y comparación de vóxeles.
- [Pestañas MPR 2D y MPR 3D del 03-12-2026](evidence/2026-12-03-mpr-split/README.md): apertura, navegación y paquetes verificados.
- [Verificaciones de scripts del 02-12-2026](evidence/2026-12-02-maint004/README.md): métricas, logs, auditoría y hashes conservados desde el laboratorio.
- Las imágenes de docs/img se retiraron por pedido del usuario el 2026-12-02. Se conservan resultados numéricos y descripciones escritas; las pruebas pueden generar nuevas capturas en un destino de trabajo elegido.

## Control del proyecto

El [tablero](../boards.md) reúne las tareas abiertas. Las [tareas completadas de la V1](fix.md) conservan sus requisitos, resultados e historial de pruebas. Consulte también las [reglas de trabajo](../AGENTS.md), las [reglas técnicas](development/rules.md), la [especificación](development/specify.md), el [catálogo de scripts](development/SCRIPTS.md) y el [historial de cambios](CHANGELOG.md).

Compilar una plataforma no implica haber ejecutado la aplicación en ella. Wine, QEMU y ejecución nativa se identifican por separado; los informes históricos no certifican automáticamente una revisión posterior del código.
