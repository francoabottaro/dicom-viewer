# Compilar y empaquetar

La línea base local es Go 1.27.4 y Fyne 2.8.3 con CGO. Las versiones exactas están en go.mod y go.sum. El usuario final ejecuta el artefacto correspondiente sin herramientas de desarrollo.

| Objetivo | Requisitos de compilación |
|---|---|
| Linux amd64 | GCC, pkg-config y cabeceras X11, OpenGL/EGL, Wayland y XKB. La build local usa Debian 12 bookworm. |
| Windows 386 y amd64 desde Linux | MinGW-w64 GCC y windres para i686 o x86_64. Se enlaza el runtime del compilador en el PE gráfico. |
| macOS amd64/arm64 | SDK de Apple y clang, preferentemente runner nativo. Fyne CLI v1.7.5 empaqueta el ejecutable con Info.plist e icono. |
| Linux secundarias | Compilador C y bibliotecas del destino. En Debian multiarch usar PKG_CONFIG_LIBDIR del triplete y CC=i686-linux-gnu-gcc o aarch64-linux-gnu-gcc. |

En Debian bookworm, los paquetes de desarrollo usados son gcc, libgl1-mesa-dev, xorg-dev, libwayland-dev y libxkbcommon-dev. Para los PE se utilizan gcc-mingw-w64-i686 y gcc-mingw-w64-x86-64. Xvfb, xauth, xdotool, dcmtk y python3-pydicom/python3-numpy se utilizan exclusivamente para pruebas.

El refinamiento de fuentes usa también python-xlib para medir píxeles/latencias de la ventana nativa. En el laboratorio se aislaron pydicom3.0.2, NumPy2.5.5 y python-xlib0.33 en un entorno Python de pruebas; ninguno forma parte de la distribución ni es requisito del usuario. `scripts/bench/bench-sources.py` usa sólo biblioteca estándar Python para orquestar el ejecutable de pruebas Go. [Reproducción y condiciones](PERFORMANCE.md#refinamiento-de-fuentes-req-046).

```sh
make build
make run ARGS='testdata/dicom/NATIVE16'
make build-windows-386 build-windows-amd64
make audit-deps package
```

En una consola PowerShell de desarrollo con los cross-compilers en PATH puede ejecutarse `./scripts/build/build.ps1 -Arch 386`. Para macOS, ejecutar `make tools` y el objetivo `build-macos-amd64` o `build-macos-arm64`. `make build-all` presupone que se han preparado todos los compiladores y SDK. fyne-cross v1.6.3 es una alternativa de desarrollo donde exista la imagen y el SDK adecuados. La ruta validada para Windows usa MinGW directamente.

`make clean` retira sólo perfiles y cobertura. `make distclean` retira además ejecutables, paquetes, registros y checksums conocidos de dist/, conservando estudios y configuración. Consulte el [alcance de la limpieza](MAINTENANCE.md#productos-regenerables). `make checksums` verifica el manifiesto de paquetes y calcula SHA-256 sólo para su selección. `make package` conserva binarios por plataforma y genera nombres descriptivos en dist/packages/. La compilación de producción usa trimpath, -s -w, GOAMD64=v1 y subsistema GUI en Windows. La construcción de Windows incluye un icono y VERSIONINFO.

## Pruebas obligatorias y publicación

Active el control local en cada clon con `git config core.hooksPath scripts/git-hooks`. Antes de subir una rama o etiqueta, el hook verifica una copia limpia de cada commit de destino con `go test ./...`, `go vet ./...`, `go test -race -tags ci ./...` y `make test-scripts`. Se necesitan Go, Python, Make y las dependencias de compilación del sistema.

La rama principal se integra por pull request y exige el estado **Pruebas locales**. Con `gh` autenticado y `jq` instalado, ejecute `scripts/git-hooks/report-local <número-de-PR>` después de subir la rama. El script prueba el commit exacto del pull request e informa el resultado a GitHub. GitHub Actions está desactivado. Sólo debe informar estados una cuenta de confianza con permiso de escritura.

Para publicar, verifique localmente la revisión de la rama principal y compile los cinco destinos de Linux y Windows. Ejecute `make audit-deps package TARGETS='linux-amd64 linux-386 linux-arm64 windows-386 windows-amd64'` y luego `python3 scripts/build/release.py dist dist/downloads`. Compruebe las sumas SHA-256 y suba únicamente los ZIP y el listado de sumas a una publicación de GitHub. Los ZIP incluyen la licencia y los avisos de terceros. La validación nativa por plataforma se realiza en equipos o entornos locales compatibles. macOS permanece pendiente de validación gráfica.

Los scripts de compilación y `make run` aplican `-tags no_animations` para usar el cursor fijo y evitar repintados en reposo. Los indicadores de carga muestran tres puntos estáticos y el texto de la operación. Para reproducir este comportamiento con `go run` o `go build` directos, use el mismo tag.

La ventana usa `assets/icon.png` de256×256 integrado y Windows añade el ICO multirresolución. macOS usa también `assets/icon.png` como fuente para ICNS. No depende de la antigua copia `icono.png` ni del SVG retirado; la build/ejecución con SDK Apple sigue pendiente. Si se proporciona un nuevo original, estos comandos regeneran los recursos con ImageMagick.

```sh
magick /ruta/al/original.png -resize 256x256 -strip PNG32:assets/icon.png
magick assets/icon.png -define icon:auto-resize=256,128,64,48,32,24,16 assets/icon.ico
```

Las bibliotecas del sistema y los runners pueden recibir actualizaciones. Conservar la identificación de imagen, compilador C, resultado de auditoría y hashes con cada entrega. El contenedor local de desarrollo utilizó golang:1.27.4-bookworm con digest sha256:ce59b41415e2524ae99926fe1f37ce48ba8c194dcbd2a56a65436cdcefa2bd34.

Para los ELF secundarios, los paquetes Debian `libc6-dev-i386-cross` y `libc6-dev-arm64-cross` aportan las cabeceras de libc del destino. Es necesario instalarlos explícitamente cuando GCC se instala con `--no-install-recommends`.

En esta revisión se recompilaron cinco ejecutables: Linux amd64/386/arm64 y Windows386/amd64. El lector de pruebas Linux386 generado con `CGO_ENABLED=0` todavía declara el intérprete ELF32 y `libdl.so.2` por una dependencia; pasó dentro del contenedor con bibliotecas32, mientras que el host sin ese cargador no puede iniciarlo. No se infiere enlace estático por desactivar CGO, ni se aplica ese modo a la aplicación Fyne. Los tests de imaging se compilaron para macOS amd64/arm64 sin ejecutarse; faltan el SDK y la validación gráfica nativa.

Las herramientas están organizadas y documentadas en el [catálogo de scripts](SCRIPTS.md). Cada compilación genera build.json; empaquetar exige registros que coincidan con las fuentes actuales. Reconstruya los destinos antiguos antes de empaquetarlos. `make package TARGETS=linux-amd64` limita la selección; sin TARGETS descubre los destinos presentes y falla si falta alguno de sus artefactos.

## Generar paquetes de muestra

Git no incluye dist ni los ejecutables. Los ejemplos se generan localmente con los fantomas versionados; los comandos siguientes requieren las dependencias Linux y MinGW descritas arriba. Ejecútelos desde la raíz:

```sh
make build-linux-amd64 build-windows-386
make package TARGETS='linux-amd64 windows-386'
mkdir -p dist/examples
DICOM_VIEWER_BINARY="$PWD/dist/linux-amd64/dicom-viewer" \
  DICOM_VALIDATE_PACKAGE="$PWD/dist/examples/Visor-Linux-x64-fantoma.zip" \
  go test -count=1 -run '^TestPortablePackage$' ./internal/infra/transfer
DICOM_VIEWER_TARGET=windows/386 \
  DICOM_VIEWER_BINARY="$PWD/dist/windows-386/dicom-viewer.exe" \
  DICOM_VALIDATE_PACKAGE="$PWD/dist/examples/Visor-Windows-x86-fantoma.zip" \
  go test -count=1 -run '^TestPortablePackage$' ./internal/infra/transfer
make checksums CHECKSUM_ARGS=--include-examples
```

Descomprima el ZIP completo y ejecute DICOMViewer sin argumentos; seleccione **Mi biblioteca** y pulse la tarjeta de serie. En Linux conserve el permiso de ejecución. Cada paquete contiene un fantoma NATIVE8 de una imagen4×2; no sirve para MPR. Los ocho grises se verifican con el smoke descrito en el [catálogo de scripts](SCRIPTS.md).

Los antiguos ejemplos locales de comparación y MPR no forman parte de Git ni se generan mediante estos comandos. Para comparar, prepare dos subcarpetas sintéticas y seleccione su raíz desde **Ver → Comparar carpetas**. Para MPR, use una pila con geometría explícita como se describe en la [guía MPR](../user/MPR.md). Las instrucciones de la [guía de uso](../user/GUIDE.es.md) se aplican a esos orígenes.
