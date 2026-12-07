# Mantenimiento del repositorio · REQ-020–024

## Archivos que se conservan

El código, los recursos embebidos (`internal/domain/presets/resources`, `internal/shared/i18n` y `assets`), las pruebas, los fantomas de `testdata` y los registros escritos de mediciones forman parte del proyecto. `assets/icon.png` es la fuente de icono compartida por la ventana y el empaquetado macOS; Windows usa también `assets/icon.ico`. Se retiraron las copias antiguas `icono.png` y `assets/icon.svg`. Por pedido explícito del usuario del 2026-12-02 también se retiró docs/img: 25 capturas (2.401.334 bytes). Se conservaron resultados escritos, datos TXT/CSV/JSON y scripts de reproducción; esta eliminación no afecta los iconos de la aplicación.

`dist/` permanece fuera de Git. Contiene ejecutables, ejemplos, estudios y configuraciones que pueden estar en uso; no se debe borrar en una limpieza rutinaria. Tampoco se borran carpetas `studies`, bibliotecas externas, exportaciones, preferencias o cachés de datos médicos sin una acción explícita y confinada. Los archivos de benchmark conservan evidencia histórica en `docs/evidence/benchmarks/`; sus explicaciones los enlazan. Los registros de MAINT-004 están en `docs/evidence/2026-12-02-maint004/`.

## Productos regenerables

La limpieza de esta entrega retiró sólo `coverage.out`, `profiles/cpu.pprof`, `profiles/heap.pprof` y `profiles/viewport.test`. Eran cobertura, perfiles y un ejecutable de pruebas generados; no son necesarios para ejecutar ni compilar el visor. Sus nombres ya estaban excluidos mediante `.gitignore`.

Se regeneran con `make coverage` y `make profile` en un entorno que tenga las dependencias de desarrollo. **`make clean` conserva dist/** y retira únicamente cobertura/perfiles. `make distclean` retira explícitamente ejecutables, paquetes, registros y checksums conocidos; úselo cuando se quiera reconstruir esos artefactos. Nunca usar `git clean -fdx` como sustituto de una limpieza selectiva: puede eliminar estudios y configuraciones ignorados.

## Validación

En un entorno con las bibliotecas gráficas de Fyne:

```sh
go test ./...
go vet ./...
```

Para los tests de interfaz con driver de pruebas y sin dependencias gráficas de escritorio:

```sh
go test -tags ci ./...
go vet -tags ci ./...
go test -race -tags ci ./internal/shared/i18n ./internal/shared/help ./internal/domain/measurement ./internal/app/session ./internal/ui/...
```

MAINT-007 organiza el código por capas y agrupa Bienvenida e Inicio por flujo. Para una regresión de escritorio use `go test -tags ci ./internal/ui/home/shell -run NOMBRE -count=1`. Para comprobar todo el árbol de UI use `./internal/ui/...` y para validar las dependencias use `go test ./internal -run TestLayerDependencies`. [Arquitectura](ARCHITECTURE.md).

Antes de confirmar cambios: `git diff --check`, revisar `git diff --cached` y añadir rutas explícitas por módulo. Los recursos embebidos y los tests deben acompañar al código que los utiliza. Cada cambio que cruce capas se verifica compilando sus consumidores. Los commits de dominio, fuentes, MPR y localización se separan de esta integración. No incluir resultados generados, estudios privados ni archivos de configuración de usuario.

## English

Keep source code, embedded resources, synthetic test fixtures, written test results and benchmark data. `dist/` is ignored and may contain active executables, studies and user settings; preserve it during routine cleanup. Earlier maintenance removed regenerable coverage/profiling outputs and duplicate icon sources. On 2026-12-02 the user explicitly requested removal of docs/img (25 screenshots, 2,401,334 bytes); written results and reproduction scripts remain. Application icons were preserved: `assets/icon.png` and `assets/icon.ico`.

`make coverage` and `make profile` regenerate the removed development outputs. `make clean` removes only coverage/profiling outputs. Explicit `make distclean` also removes known distribution binaries, packages, build records and checksums, preserving studies and settings. Do not use `git clean -fdx`: ignored files may include medical data and settings.

Run the commands above, inspect the staged diff, and stage explicit module paths. Keep tightly coupled Fyne adapters together so that intermediate commits compile; separate domain, source, MPR, localization and documentation changes. Never commit private studies, user settings or generated distributions. Cross-compilation, Wine tests and native platform verification remain distinct evidence.

MAINT-007 organizes the code into layers and separates Welcome from Home. Use go test ./internal -run TestLayerDependencies to check dependency boundaries. Use ./internal/ui/... for all UI packages or ./internal/ui/home/shell for workspace integration tests.
