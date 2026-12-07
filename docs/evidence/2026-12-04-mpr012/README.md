# MPR-012 · Verificación del fallo informado

El ejecutable habitual de Linux amd64 tenía el SHA-256 `60e8b7e432d62a6676ab6f1d63780d8c1d5ca98a5f37ee215c9e1ece9daa8498`. Se ejecutó una copia idéntica en Fedora 45 x86_64, con X11 en Xvfb, a 960 × 640, con escala Fyne 1 y sin emulación de CPU. Cada ensayo usó su propia configuración y caché.

Se abrió el fantoma local de 64 cortes. Desde **Ver** se abrió primero MPR 3D y luego MPR 2D. Desde la barra se probó el orden inverso. En el primer plano axial, el fondo negro dio paso a la imagen del fantoma al avanzar con la rueda. El deslizador de MPR 3D movió la proyección. Al volver a la pestaña 3D desde MPR 2D se recuperó el mismo recorte de la proyección.

| Prueba gráfica | Píxeles que cambiaron en el recorte visible |
|---|---:|
| Rueda en MPR 2D desde Ver | 38.047 de 81.250 |
| Deslizador en MPR 3D desde Ver | 6.350 de 57.000 |
| Regreso a la pestaña MPR 3D | 0 de 57.000 |
| Rueda en MPR 2D desde la barra | 40.583 de 81.250 |
| Deslizador en MPR 3D desde la barra | 6.350 de 57.000 |

Al retirar el corte 32 de una copia del fantoma, la reconstrucción se rechazó con una desviación de 1,181 mm frente a una tolerancia de 0,01219 mm. Al abrir sólo NATIVE8 se indicó que MPR requiere al menos dos cortes de la misma serie. En ambos casos quedó disponible la revisión en el visor 2D.

Pasaron tres repeticiones de las 11 pruebas focales de geometría, derivados, proyección, caché, zoom, escaneo parcial e integración. Los mismos paquetes pasaron con el detector de carreras. La cobertura del fallo informado sigue pendiente de conocer qué sucede con la serie del usuario.
