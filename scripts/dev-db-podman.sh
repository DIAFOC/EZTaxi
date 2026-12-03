#!/usr/bin/env bash
# MariaDB local desechable para desarrollo/pruebas, sin usar root del host.
# La contraseña administradora se genera y guarda fuera del repositorio,
# con permisos 0600.
#
# Uso:
#   ./scripts/dev-db-podman.sh start
#   ./scripts/dev-db-podman.sh stop
#   ./scripts/dev-db-podman.sh status
set -Eeuo pipefail

NAME="${TAXI_DEV_DB_NAME:-taxi-central-db}"
PORT="${TAXI_DEV_DB_PORT:-13306}"
IMAGE="${TAXI_DEV_DB_IMAGE:-docker.io/library/mariadb:10.11}"
STATE_DIR="${TAXI_DEV_STATE_DIR:-$HOME/.config/taxi-central-dev}"
PASS_FILE="$STATE_DIR/root.pass"
ACTION="${1:-start}"

mkdir -p "$STATE_DIR"
chmod 0700 "$STATE_DIR"

if ! command -v podman >/dev/null 2>&1; then
  echo "podman no está disponible; use MariaDB local y taxi-setup." >&2
  exit 2
fi

case "$ACTION" in
  start)
    if [[ ! -s "$PASS_FILE" ]]; then
      head -c 24 /dev/urandom | od -An -tx1 | tr -d ' \n' > "$PASS_FILE"
      chmod 0600 "$PASS_FILE"
    fi
    ROOT_PASSWORD="$(cat "$PASS_FILE")"
    if podman container exists "$NAME"; then
      podman start "$NAME" >/dev/null
    else
      podman run -d --name "$NAME" \
        -e MARIADB_ROOT_PASSWORD="$ROOT_PASSWORD" \
        -p "127.0.0.1:$PORT:3306" "$IMAGE" >/dev/null
    fi
    for _ in $(seq 1 60); do
      if podman exec "$NAME" mariadb-admin ping -uroot -p"$ROOT_PASSWORD" >/dev/null 2>&1; then
        echo "MariaDB listo en 127.0.0.1:$PORT (contenedor $NAME)."
        echo "Contraseña administradora local: $PASS_FILE"
        echo "Prepare la base con:"
        echo "  TAXI_DB_ADMIN_PASSWORD=\"\$(cat '$PASS_FILE')\" \\"
        echo "    ./bin/taxi-setup --host 127.0.0.1 --port $PORT --reset \\"
        echo "    --config-out \"\$HOME/.config/taxi-central/config.env\" \\"
        echo "    --config-readout \"\$HOME/.config/taxi-central/consulta.env\""
        exit 0
      fi
      sleep 1
    done
    echo "MariaDB no quedó disponible a tiempo." >&2
    exit 1
    ;;
  stop)
    podman rm -f "$NAME" >/dev/null 2>&1 || true
    echo "Contenedor $NAME detenido y eliminado. Los datos del contenedor también."
    ;;
  status)
    podman ps -a --filter "name=$NAME" --format 'table {{.Names}}\t{{.Status}}\t{{.Ports}}'
    ;;
  *)
    echo "Acción desconocida: $ACTION (use start, stop o status)." >&2
    exit 2
    ;;
esac
