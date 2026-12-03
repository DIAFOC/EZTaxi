#!/usr/bin/env bash
# Ejecuta pruebas de GUI sin requerir X11/OpenGL ni MariaDB.
# TAXI_GUI_EVIDENCE_DIR=/ruta/docs/evidencias guarda capturas reales del renderizado.
set -Eeuo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"
go test -tags ci ./internal/gui "$@"
