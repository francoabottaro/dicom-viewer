# Evidencia de herramientas · MAINT-004 · 2026-12-02

REQ-020–026,040,046,054,071. Registros disponibles del laboratorio, conservados durante MAINT-005 para que su consulta no dependa de /var/tmp. Los diez archivos se copiaron byte por byte; no se regeneraron cifras ni se añadieron capturas, estudios o ejecutables.

## Entorno y alcance

Fedora45/Linux amd64, Pentium Gold G6405 y Xvfb/Mesa por software; Go1.27.4. Compilación/auditoría en contenedor Debian12 con Go y MinGW. Windows386 se ejecutó bajo Wine11.21 en CPU x86-64, sin emulación CPU; no equivale a Windows nativo. No se ejecutaron PowerShell, macOS ni nuevos montajes FAT32.

Los ensayos son funcionales cortos: recursos una repetición en cuatro casos, fuentes demand/full con dos archivos sintéticos, navegación60 transiciones repartidas entre carpeta/Store/Deflate, arranque0/2 estudios con caché controlada y estrés de dos ciclos con cuatro imágenes3000² identificadas por sus píxeles. No sustituyen los [benchmarks históricos](../benchmarks/README.md) ni prueban mejoras de rendimiento. Los paquetes de muestra se extrajeron en rutas Unicode con espacios y se abrieron sin argumentos desde /; se seleccionó su estudio desde Mi biblioteca.

## Registros originales

| Archivo | Interpretación |
|---|---|
| [display.json](display.json) | Cuatro benchmarks Go con métricas, CPU y RSS; excluye Fyne/GPU. |
| [source-metrics.json](source-metrics.json) | Demanda/extracción completa sobre el corpus sintético pequeño. |
| [navigation.json](navigation.json) | Veinte transiciones por cada una de tres fuentes. |
| [startup.csv](startup.csv) | Biblioteca vacía800×600 y escritorio960×640 con dos estudios frío/caliente. |
| [linux-final.log](linux-final.log) | Repetición final Linux: NATIVE8 confirmado en el viewport. |
| [wine-retry.log](wine-retry.log) | Repetición correcta Windows386/Wine tras seleccionar explícitamente Mi biblioteca. |
| [final2-gui.log](final2-gui.log) | Estrés de dos ciclos y comprobación Linux correctos; después contiene el primer intento Wine rechazado. La tanda conjunta termina con código1; no se presenta como una ejecución completamente satisfactoria. |
| [audit.log](audit.log) | Auditoría ELF/PE de Linuxamd64, Windows386 y Windowsamd64. |
| [packages-manifest.json](packages-manifest.json) | Inventario, snapshot de fuentes y hashes de los tres artefactos de aquella compilación. |
| [artifacts-SHA256SUMS.txt](artifacts-SHA256SUMS.txt) | Ocho hashes de los artefactos y dos ZIP de muestra del laboratorio original. |

Las rutas absolutas dentro de los registros pertenecen al entorno original. Los ejecutables no se incorporan a Git. artifacts-SHA256SUMS.txt no describe el dist de otro equipo ni una compilación posterior; para generar paquetes actuales consulte [compilación](../../development/BUILD.md#generar-paquetes-de-muestra).

## Integridad y repetición

[records-SHA256SUMS.txt](records-SHA256SUMS.txt) verifica los diez registros conservados de esta carpeta, sin depender de los ejecutables externos. Desde la raíz del repositorio:

```sh
(cd docs/evidence/2026-12-02-maint004 && sha256sum -c records-SHA256SUMS.txt)
```

Los comandos y dependencias para repetir cada harness están en el [catálogo de scripts](../../development/SCRIPTS.md). La [verificación](../../development/TESTING.md#herramientas-verificables--maint-004--req-020026040046054071) conserva el resumen de15 regresiones y pruebas Go/File-set observadas. No están disponibles sus salidas completas como registros independientes y no se fabrican logs retrospectivos.
