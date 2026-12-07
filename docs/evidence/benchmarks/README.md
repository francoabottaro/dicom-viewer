# Registros históricos de rendimiento

Estos diez archivos se trasladaron desde docs/ sin cambiar sus contenidos durante MAINT-005 (2026-12-02). Conservan resultados de revisiones anteriores, no certifican la revisión actual. Hardware, condiciones, fechas e interpretación están en [rendimiento](../../development/PERFORMANCE.md); las regresiones y sus límites están en [verificación](../../development/TESTING.md).

| Registro | Contenido |
|---|---|
| [arranque-biblioteca-nvme.csv](arranque-biblioteca-nvme.csv) | Arranques alternados con0/100/1000 estudios, páginas y memoria. |
| [consumo-100-ciclos.csv](consumo-100-ciclos.csv) | RSS/PSS del ensayo histórico de cuatro imágenes y100 ciclos. |
| [display-go-bench.txt](display-go-bench.txt) | Benchmarks Go del motor de presentación. |
| [display-resources.json](display-resources.json) | CPU/RSS de procesos del motor; excluye Fyne/GPU. |
| [source-go-bench.txt](source-go-bench.txt) | Escaneo, decodificación y transferencias. |
| [source-navigation.json](source-navigation.json) | Navegación gráfica y píxeles de referencia. |
| [source-selector-bench.txt](source-selector-bench.txt) | Selector antes/después. |
| [source-startup.csv](source-startup.csv) | Arranque gráfico por tamaño de biblioteca y caché. |
| [source-strategies.json](source-strategies.json) | ZIP Store/Deflate bajo demanda frente a extracción completa. |
| [worker-queue-bench.txt](worker-queue-bench.txt) | Cola antes/después, con tanda exploratoria identificada. |

Las rutas y comandos internos de estos registros corresponden al laboratorio original y se conservan como datos. Para ejecutar las herramientas en su ubicación actual, consulte el [catálogo de scripts](../../development/SCRIPTS.md). Las capturas históricas se retiraron por pedido del usuario; este directorio no contiene imágenes.
