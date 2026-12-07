#!/usr/bin/env bash
# Internal helper: fresh scale-1 viewer/picker on the owned private display.
set -euo pipefail
[[ $# == 2 ]] || { echo 'Uso: open-welcome-folder.sh VENTANA CARPETA_SINTÉTICA' >&2; exit 2; }
qa=$(cd "$(dirname "$0")" && pwd)
exec python3 -B -c 'import sys; sys.path.insert(0,sys.argv[1]); from desktop import open_folder; open_folder(sys.argv[2],sys.argv[3])' "$qa" "$1" "$2"
