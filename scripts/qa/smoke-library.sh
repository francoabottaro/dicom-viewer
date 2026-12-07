#!/usr/bin/env bash
set -euo pipefail
qa=$(cd "$(dirname "$0")" && pwd)
exec python3 -B "$qa/run_gui.py" library "$@"
