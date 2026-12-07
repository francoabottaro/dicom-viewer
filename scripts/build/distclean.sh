#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/../.."
# Explicit removal of known distribution outputs, never studies/config/cache.
for arch in 386 amd64; do
  rm -f -- "dist/windows-$arch/dicom-viewer.exe" "dist/packages/dicom-viewer-windows-$arch.exe"
done
for arch in 386 amd64 arm64; do
  rm -f -- "dist/linux-$arch/dicom-viewer" "dist/packages/dicom-viewer-linux-$arch"
done
for arch in amd64 arm64; do
  rm -rf -- "dist/macos-$arch/DICOM Viewer.app"
  rm -f -- "dist/macos-$arch/dicom-viewer" "dist/packages/dicom-viewer-macos-$arch.zip"
done
rm -f -- coverage.out profiles/{cpu.pprof,heap.pprof,viewport.test} dist/SHA256SUMS.txt dist/examples/{Visor-Linux-x64-fantoma,Visor-Windows-x86-fantoma}.zip

for target in windows-{386,amd64} linux-{386,amd64,arm64} macos-{amd64,arm64}; do rm -f -- "dist/$target/build.json"; done
rm -f -- dist/packages/manifest.json
