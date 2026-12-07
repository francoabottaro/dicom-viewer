#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/../.."
root_scripts="$PWD/scripts/build"
os=${1:-$(go env GOOS)}
arch=${2:-$(go env GOARCH)}
dist=${DICOM_DIST_DIR:-$PWD/dist}
mkdir -p "$dist"
dist=$(cd "$dist" && pwd)
dir="$dist/$os-$arch"
export GOOS="$os" GOARCH="$arch" CGO_ENABLED=1 GOAMD64=v1
# Fyne can keep repainting after repeated editing of its search field.
flags=(-tags no_animations -trimpath -buildvcs=false)
case "$os" in
 windows)
  case "$arch" in 386) prefix=i686-w64-mingw32;; amd64) prefix=x86_64-w64-mingw32;; *) exit 2;; esac
  export CC=${CC:-$prefix-gcc}
  # A private source tree keeps Windows resources out of concurrent builds and go vet.
  tree=$(mktemp -d); trap 'rm -rf "$tree"' EXIT
  tar --exclude='*.syso' -cf - go.mod go.sum license.go LICENSE cmd internal assets | tar -xf - -C "$tree"
  out="$dir/dicom-viewer.exe"; mkdir -p "$dir"
  (cd "$tree"; "${WINDRES:-$prefix-windres}" -I assets -i assets/viewer.rc -O coff -o "cmd/viewer/resource_windows_$arch.syso"
   go build "${flags[@]}" -ldflags '-s -w -H=windowsgui -extldflags=-static' -o "$out" ./cmd/viewer)
  ;;
 linux)
  if [[ $(go env GOHOSTARCH) != "$arch" && -z ${CC:-} ]]; then
   case "$arch" in 386) export CC='gcc -m32';; arm64) export CC=aarch64-linux-gnu-gcc;; esac
  fi
  mkdir -p "$dir"; go build "${flags[@]}" -ldflags '-s -w' -o "$dir/dicom-viewer" ./cmd/viewer
  ;;
 darwin)
  dir="$dist/macos-$arch"; mkdir -p "$dir"
  root=$PWD
  go build "${flags[@]}" -ldflags '-s -w' -o "$dir/dicom-viewer" ./cmd/viewer
  fynebin=${FYNE_CLI:-$(go env GOPATH)/bin/fyne}
  icon_file="$root/assets/icon.png"
  (cd "$dir" && "$fynebin" package -os darwin --source-dir "$root/cmd/viewer" \
    -executable "$dir/dicom-viewer" -name "DICOM Viewer" -app-id org.dicomviewer.desktop \
    -app-version 0.1.0 -app-build 1 -icon "$icon_file" --use-raw-icon)
  rm "$dir/dicom-viewer"
  ;;
 *) exit 2;;
esac

python3 "$root_scripts/artifacts.py" record-build "${os/darwin/macos}-$arch" --dist "$dist"
