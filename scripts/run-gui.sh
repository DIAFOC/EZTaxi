#!/usr/bin/env bash
# Compila (si hace falta) y abre la GUI local de inmediato.
# Uso:
#   ./scripts/run-gui.sh
#   TAXI_CONFIG=/ruta/config.env ./scripts/run-gui.sh
#   ./scripts/run-gui.sh --config /ruta/config.env --healthcheck
set -Eeuo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
CONFIG="${TAXI_CONFIG:-$HOME/.config/taxi-central/config.env}"
HAS_CONFIG=0
for arg in "$@"; do
  case "$arg" in
    --config|--config=*) HAS_CONFIG=1 ;;
  esac
done

if [[ "$HAS_CONFIG" -eq 0 && ! -f "$CONFIG" ]]; then
  echo "No existe la configuración $CONFIG." >&2
  echo "Ejecute taxi-setup o indique --config /ruta/config.env." >&2
  exit 2
fi

if [[ ! -x "$ROOT/bin/taxi-central-gui" || "${TAXI_GUI_REBUILD:-0}" == "1" ]]; then
  "$ROOT/scripts/build-gui.sh"
fi

if [[ "$HAS_CONFIG" -eq 0 ]]; then
  set -- --config "$CONFIG" "$@"
fi
exec "$ROOT/bin/taxi-central-gui" "$@"
