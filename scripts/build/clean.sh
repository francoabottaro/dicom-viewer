#!/usr/bin/env bash
# Routine development cleanup. Distribution binaries and studies are preserved.
set -euo pipefail
cd "$(dirname "$0")/../.."
rm -f -- coverage.out profiles/{cpu.pprof,heap.pprof,viewport.test}
