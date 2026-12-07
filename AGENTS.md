# Trabajo en este repositorio

Al abrir una sesión, leer AGENTS.md, docs/development/rules.md, docs/development/specify.md y boards.md, en ese orden. Inspeccionar los archivos y el estado de Git. Recuperar el contexto de esos documentos y continuar la tarea pendiente de mayor prioridad que se pueda ejecutar.

- Leer docs/development/specify.md antes de implementar cualquier funcionalidad y docs/development/rules.md antes de modificar código.
- Vincular tareas y pruebas con los identificadores REQ. Marcar la tarea IN PROGRESS antes de trabajar. Evitar repetir tareas completadas salvo que se documente la justificación.
- Actualizar boards.md después de cada tarea relevante. Registrar decisiones y razones, archivos, pruebas, resultados medidos, bloqueos y siguiente trabajo.
- Ejecutar las pruebas aplicables antes de marcar DONE. Mantener en TESTING o BLOCKED lo que carezca de evidencia.
- Mantener especificación, tablero y documentación sincronizados con el código. Conservar el historial y la razón de cualquier cambio de requisito.
- Mantener el alcance de un visor sencillo. Toda ampliación necesita una necesidad real. Los requisitos explícitos del usuario solamente cambian con su autorización.

La biblioteca portable y el flujo abrir/agregar/exportar se rigen por REQ-027–040. Conservar el código y las tareas existentes. Priorizar copia y exportación convencionales antes de paquetes y validación de File-set.

Para la evidencia de portabilidad, abrir el paquete descomprimido sin argumentos y seleccionar su estudio desde Mi biblioteca. Registrar el sistema donde se hizo la prueba y si se utilizó emulación.

Con el fantoma de muestra NATIVE8, [la prueba de escritorio](scripts/qa/smoke-library.sh) permite repetir esa selección y contrastar los ocho grises de la captura con la referencia.

Las guías se organizan por uso, desarrollo, referencia y evidencia en [docs/README.md](docs/README.md). Al mover o unificar documentos, actualizar enlaces relativos y anclas; conservar los identificadores REQ y distinguir resultados históricos de comportamiento vigente.

Entre los Markdown, sólo AGENTS.md, boards.md y README.md/README.en.md permanecen en la raíz. El resto, incluido el catálogo de scripts y el historial, va dentro de docs. Conservar registros escritos en docs/evidence con su contexto; no añadir capturas a docs.
