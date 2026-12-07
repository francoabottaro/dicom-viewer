param([ValidateSet("386", "amd64")][string]$Arch = "amd64")
$ErrorActionPreference = "Stop"
$repo = (Resolve-Path (Join-Path $PSScriptRoot "../..")).Path
$dist = if ($env:DICOM_DIST_DIR) {
    if ([System.IO.Path]::IsPathRooted($env:DICOM_DIST_DIR)) { $env:DICOM_DIST_DIR }
    else { Join-Path $repo $env:DICOM_DIST_DIR }
} else { Join-Path $repo "dist" }
$dist = [System.IO.Path]::GetFullPath($dist)
$tree = Join-Path ([System.IO.Path]::GetTempPath()) ("dicom-build-" + [guid]::NewGuid())
$names = @("GOOS", "GOARCH", "GOAMD64", "CGO_ENABLED", "CC")
$old = @{}
foreach ($n in $names) { $old[$n] = [Environment]::GetEnvironmentVariable($n) }
New-Item -ItemType Directory $tree | Out-Null
Push-Location $tree
try {
    foreach ($part in @("go.mod", "go.sum", "license.go", "LICENSE", "assets", "cmd", "internal")) {
        Copy-Item -Path (Join-Path $repo $part) -Destination $tree -Recurse
    }
    $env:GOOS = "windows"
    $env:GOARCH = $Arch
    $env:GOAMD64 = "v1"
    $env:CGO_ENABLED = "1"
    $prefix = if ($Arch -eq "386") { "i686-w64-mingw32" } else { "x86_64-w64-mingw32" }
    $env:CC = "$prefix-gcc"
    & "$prefix-windres" -I assets -i assets/viewer.rc -O coff -o "cmd/viewer/resource_windows_$Arch.syso"
    if ($LASTEXITCODE) { throw "Falló la creación del recurso de Windows" }
    $out = Join-Path $dist "windows-$Arch"
    New-Item -ItemType Directory -Force $out | Out-Null
    go build -tags no_animations -trimpath -buildvcs=false -ldflags "-s -w -H=windowsgui -extldflags=-static" -o (Join-Path $out "dicom-viewer.exe") ./cmd/viewer
    if ($LASTEXITCODE) { throw "Falló la compilación" }
    python (Join-Path $repo "scripts/build/artifacts.py") record-build "windows-$Arch" --dist $dist
    if ($LASTEXITCODE) { throw "Falló el registro de compilación" }
} finally {
    Pop-Location
    foreach ($n in $names) { [Environment]::SetEnvironmentVariable($n, $old[$n]) }
    Remove-Item -Recurse -Force $tree
}
