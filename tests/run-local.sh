#!/usr/bin/env bash
# Flujo reproducible de pruebas locales:
#   1. construye binarios estáticos
#   2. inicia MariaDB en un contenedor rootless
#   3. prepara la base con datos ficticios
#   4. ejecuta la matriz P01–P23 y guarda evidencias
#
# No usa ni imprime contraseñas; se generan en el directorio de estado.
set -Eeuo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
STATE_DIR="${TAXI_DEV_STATE_DIR:-$HOME/.config/taxi-central-dev}"
CONFIG_DIR="${TAXI_E2E_CONFIG_DIR:-$HOME/.config/taxi-central-e2e}"
ADMIN_PASS_FILE="$STATE_DIR/root.pass"

cd "$ROOT"
make build
./scripts/dev-db-podman.sh start

mkdir -p "$CONFIG_DIR"
chmod 0700 "$CONFIG_DIR"
TAXI_DB_ADMIN_PASSWORD="$(cat "$ADMIN_PASS_FILE")" \
  ./bin/taxi-setup --host 127.0.0.1 --port "${TAXI_DEV_DB_PORT:-13306}" --reset \
    --config-out "$CONFIG_DIR/config.env" \
    --config-readout "$CONFIG_DIR/consulta.env"

TAXI_CONFIG="$CONFIG_DIR/config.env" \
TAXI_READ_CONFIG="$CONFIG_DIR/consulta.env" \
  ./tests/matriz-pruebas.sh

TAXI_CONFIG="$CONFIG_DIR/config.env" ./tests/crud-extra.sh

echo
echo "Para ejecutar la prueba de portabilidad:"
echo "  TAXI_CONFIG='$CONFIG_DIR/config.env' TAXI_READ_CONFIG='$CONFIG_DIR/consulta.env' \\"
echo "    ./tests/distrobox-portabilidad.sh"
