# Cierre de pendientes del tablero

## Apertura MPR y derivados DICOM

MPR-009 usa la actividad de escaneo del origen seleccionado para avisar cuando el catálogo todavía está incompleto. La regresión ejecuta el escáner sobre cuatro DICOM sintéticos y detiene la aplicación de eventos de catálogo al publicar el primer corte. El botón muestra el aviso mientras queda un solo corte y, al finalizar el escaneo, abre los cuatro. La prueba de integración de escritorio también recorre los modos MPR ortogonal 2D y 3D.

MPR-010 se verificó con dicom3tools 1.00, snapshot 20261125045859, compilado y ejecutado en Linux amd64. Antes de la corrección el validador detectó la ausencia de Laterality y PatientOrientation en los dos planos. Después aceptó los derivados coronales y sagitales de una pila sintética de 64 cortes, con lateralidad derecha y con lateralidad desconocida. Los dos casos desconocidos conservaron el aviso de lateralidad vacía del validador. Las coordenadas y cosenos de Image Plane siguen describiendo la orientación. La caché conserva su raíz y cambia la versión del manifiesto para reconstruir los derivados anteriores. [PS3.3 2026c, Secondary Capture](https://dicom.nema.org/medical/dicom/2026c/output/chtml/part03/sect_A.8.html)

## DICOMDIR y sesión KDE

DEMO-001 abrió un paquete Linux recién descomprimido con ruta Unicode, sin argumentos y desde otro directorio. Se seleccionó la serie desde **Mi biblioteca** en Fedora 45 con KWin 6.8.3 y XWayland, en una sesión gráfica aislada. El comparador verificó los ocho grises del viewport. [Registro de KDE](kde-viewport.txt)

PORT-010 corrigió RecordInUseFlag de UL a US antes de que godicom calcule los offsets. pydicom con Python -O verificó los registros, las referencias y ambos hashes de los originales. dicom3tools aceptó el directorio corregido y mantuvo una advertencia por el nombre sintético en un formato retirado. La validación por perfiles de clase y medio sigue abierta. [Registro del validador](dicomdir.txt)

## Memoria de escritorio

La diferencia de heap entre el inicio y el ciclo 20 apuntó a unos 30 MiB en la ruta que actualizaba la miniatura de tarjetas retiradas por el filtro. El código anterior aplicaba un icono de reemplazo y llamaba a Refresh antes de descartar el widget. La corrección libera la imagen y el callback de la tarjeta descartada sin regenerar el SVG. Una regresión verifica ambos recursos al filtrar. [Perfil anterior](heap-difference-before.txt)

El visor actualizado pasó los 100 ciclos con los cuatro fantomas de 3000 × 3000, en el mismo host Fedora 45 amd64 con Pentium G6405, Xvfb y un límite de grupo de 2 GiB. El RSS al final bajó de 716.052 KiB en QA-001 a 424.192 KiB en esta ejecución, alrededor de un 41 %. El grupo registró cero OOM. El objetivo de memoria sigue abierto. El RSS del ensayo anterior y el de esta repetición se toman como observaciones de memoria. Hubo otras tareas concurrentes y el tiempo de los dos ensayos no se usa como comparación. [Registro de 100 ciclos](stress-100.txt) · [QA-001](../2026-12-03-qa001/README.md)
