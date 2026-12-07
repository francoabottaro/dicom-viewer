# Compatibilidad y limitaciones · Versión 0.1.0

## Plataformas y validación

Compilar, ejecutar bajo Wine/QEMU y validar nativamente son evidencias distintas. Esta matriz conserva resultados observados; no certifica la última revisión del código para todas las plataformas.

| Plataforma | Artefacto | Ejecución observada | Pendiente |
|---|---|---|---|
| Windows 386 | PE32 i386 GUI | Suite Go, argumentos, teclado y paquete abierto desde Mi biblioteca en Wine sobre x86-64 | Windows 10 de 32 bits limpio, Explorer, USB y cambio de letra |
| Windows amd64 | PE32+ x86-64 GUI | Suite Go, argumentos, teclado y paquete abierto desde Mi biblioteca en Wine | Windows limpio y uso mediante doble clic |
| Linux amd64 | ELF x86-64 | X11, Weston con entrada, XWayland, cuatro visores e Intel UHD 610 en Fedora. Paquete en FAT32 de sólo lectura, sin red ni toolchain, en un invitado Linux con bibliotecas Debian 12 y KVM | Distribuciones anteriores, HDD y dispositivo USB físico |
| macOS Intel | Objetivo de compilación y workflow | Pendiente | Compilar .app, auditar con otool, Finder, Retina, App Translocation y firma |
| macOS Apple Silicon | Objetivo de compilación y workflow | Pendiente | Igual que Intel, en procesador Apple |
| Linux 386, experimental | ELF i386 | Suite Go de 32 bits y paquete abierto desde Mi biblioteca en Debian multiarch sobre CPU x86-64. Ocho grises comparados en el visor | Ordenador de 32 bits con 2 GB |
| Linux ARM64, experimental | ELF AArch64 | Paquete abierto desde Mi biblioteca mediante qemu-aarch64 con bibliotecas arm64. Ocho grises comparados en el visor | Equipo ARM64 real y presupuesto de recursos |

La línea base de Go 1.27.4 incluye Windows 10 o Server 2016 en adelante y macOS 13 en adelante. El ejecutable x86 de 32 bits utiliza SSE2. Los amd64 usan GOAMD64=v1. El mínimo probado para cada escritorio figura en la tabla. [Requisitos del toolchain Go](https://go.dev/wiki/MinimumRequirements).

## Auditoría del ejecutable

- **Windows**. objdump identificó subsistema GUI, sección de recursos e importaciones GDI32, KERNEL32, msvcrt, OPENGL32, SHELL32 y USER32 en ambos PE. El recurso incluye icono y VERSIONINFO. El arranque en Wine ejercita la carga dinámica en esa implementación.
- **Linux**. Los tres ELF tienen entradas NEEDED para libwayland-client.so.0, libGL.so.1, libm.so.6 y libc.so.6. El símbolo de glibc de mayor versión declarado por los binarios es GLIBC_2.34. Se construyeron con Debian 12 y glibc 2.36. ldd en amd64 resolvió también X11, XCB, GLX, GLdispatch y dependencias transitivas. El escritorio aporta cargador dinámico y controlador OpenGL. Un entorno X11 sin libwayland-client.so.0 falló antes de abrir la ventana. Un entorno sin D-Bus mostró un aviso de Fyne sobre seguimiento del tema y permitió trabajar.
- **macOS**. El repositorio contiene el empaquetado con Fyne CLI. Los resultados de un runner nativo, la firma y la notarización quedan pendientes. El workflow no publica releases.

Los nombres de distribución y sus hashes se generan con `make package`. Los informes locales se reproducen con `make audit-deps`. [Herramientas de desarrollo Fyne](https://docs.fyne.io/started/quick/).

En Wayland se observó la creación del toplevel y la presentación de una superficie en Weston con entrada de teclado/ratón. En XWayland se abrió el archivo por argumento y se ejercitaron layout y teclado. Al forzar Wayland con Weston headless sin wl_seat se produjo una caída dentro de glfwInit antes de crear la ventana. Este último entorno queda fuera de los validados.

## Tamaños históricos de artefactos

Registro conservado de una compilación anterior. Estas cifras no describen necesariamente los archivos actuales de dist ni el código más reciente. Para una entrega concreta use su manifiesto SHA-256 y su informe de compilación.

| Binario | Bytes |
|---|---:|
| Windows 386 | 28.624.384 |
| Windows amd64 | 32.881.664 |
| Linux amd64 | 33.183.440 |
| Linux 386 | 27.794.592 |
| Linux arm64 | 31.011.920 |

Los cinco ejecutables de ese registro estaban por debajo de 35 MB decimales. La ruta relativa de una biblioteca se probó con letras R: y S: sobre una unidad virtual aislada en Wine de 32 y 64 bits.

## Limitaciones vigentes

- REQ-047–054 añade [presets/LUT/pseudocolor y sincronización](../user/DISPLAY.md) sobre monocromo nativo de un frame. Siguen pendientes RGB/YBR/PALETTE intrínsecos, Enhanced/per-frame, GSPS/GSDF de pantalla y LOG/LOG_INV/SIGMOID_NORM. El automático fija la ventana por serie; puede recalcularse seleccionándolo otra vez. Sincronización2D conservadora dentro del mismo estudio/paciente/modalidad; geometría/corte no se extrapolan a otras series. Imágenes publicadas en Fyne no se reciclan sin garantía de propiedad. RGBA requiere cuatro veces los bytes de superficie gris. Las mediciones del motor no certifican latencia/RSS de UI ni de otras plataformas.

- El visor carece de validación diagnóstica clínica o regulatoria. El pipeline probado se limita a radiografías monocromas Part 10 de un frame. Las transferencias y objetos admitidos para visualizar o copiar están en [soporte DICOM](DICOM_SUPPORT.md).
- REQ-042 añade [MPR ortogonal](../user/MPR.md) para pilas monocromas nativas con geometría explícita. La vista exacta requiere espaciado regular. Las pilas ortogonales con espaciado irregular permiten una vista aproximada previa confirmación. Las pilas oblicuas y el gantry tilt se rechazan. La vista aproximada usa los cortes disponibles sin interpolar huecos ni persistir derivados. Volumen crudo 256 MiB/128 MiB en Bajo consumo, hasta dos pestañas; el RSS total incluye memoria adicional. Caché persistente sin cuota automática. Las pruebas sintéticas y la relectura de derivados no constituyen validación clínica ni certificación de IOD con herramienta externa.
- El File-set generado se verificó con dos instancias CR y selecciones parciales. Se requieren pruebas por perfil antes de declarar conformidad de medios. La exportación convencional permite transportar originales sin depender de ese índice.
- macOS necesita compilación y ejecución nativas. Permanecen pendientes Finder, firma/notarización, preservación de atributos extendidos y bundles con enlaces simbólicos. El empaquetador informa un error ante un recurso especial que no puede copiar. En Windows falta una prueba nativa en instalación limpia, incluidos UNC y cambios de letra reales.
- Los presupuestos de RSS en vacío y con una imagen se superaron bajo Mesa por software. Con Intel UHD 610 se superó el presupuesto en vacío. En Mesa software se registró además un pico de 364,3 MiB al interactuar con cuatro originales durante 100 ciclos bajo un límite de 2 GiB. Faltan el ensayo en hardware físico de 2 GB, HDD, USB, interrupción eléctrica durante escritura y sesiones de varias horas.
- El tamaño de ventana se guarda al cerrar. La ventana se centra al abrir. La recuperación de posición exacta entre monitores, pruebas en 4K y asociaciones del explorador quedan pendientes. Las anotaciones y el estado de los visores son temporales.
- La biblioteca se descubre al iniciar o al actualizar. Quitar una referencia la oculta durante la sesión. Al actualizar reaparece si los archivos siguen en la biblioteca. El borrado confirmado se limita a copias creadas por importación. Un ZIP que contiene otros objetos o adjuntos debe mantenerse íntegro.
- Las opciones de ZIP predeterminadas admiten 10.000 entradas y256MiB por miembro; el directorio central tiene un máximo de8MiB. REQ-043 incorpora ZIP64 de un volumen dentro de esos límites. ZIP cifrado, multivolumen y ZIP anidado quedan fuera. El límite por archivo de FAT32 también afecta a paquetes y exportaciones. [Fuentes y temporales](SOURCES.md).
- Las copias de sesión sobre un medio no escribible son temporales y se eliminan al salir normalmente. Deben exportarse a un destino permanente para conservarlas. Un cierre forzoso puede dejar residuos privados; no se eliminan automáticamente sesiones ajenas. El lector continúa requiriendo Part10 y no adivina la sintaxis de un dataset sin preámbulo.
- La pérdida de un dispositivo USB durante una exportación se comprobó en QEMU con un disco FAT32 desechable. La recuperación tras la desconexión o pérdida de alimentación de un dispositivo físico queda pendiente. [Ensayo de medios extraíbles](../evidence/2026-11-29-fat32.md).
- La interfaz ofrece ES/EN con cambio en vivo y diccionarios embebidos (REQ-063). Los nombres del fabricante y los datos DICOM conservan su idioma original; Fyne puede usar el locale del escritorio para controles propios. Otros idiomas no están incorporados. Consulte la [guía de uso](../user/GUIDE.es.md#idioma).

