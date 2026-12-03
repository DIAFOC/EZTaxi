#!/usr/bin/env bash
# Arranca MariaDB y la aplicación dentro de la imagen OCI.
# La cuenta administradora solo prepara la base la primera vez.
set -Eeuo pipefail

SECRETS_DIR="${TAXI_SECRETS_DIR:-/var/lib/taxi-central}"
APP_CONFIG="${TAXI_CONFIG:-$SECRETS_DIR/config.env}"
READ_CONFIG="${TAXI_READ_CONFIG:-$SECRETS_DIR/consulta.env}"
SQL_DIR="${TAXI_SQL_DIR:-/opt/taxi/db}"
SOCKET="/run/mysqld/mysqld.sock"
ROOT_PASS_FILE="$SECRETS_DIR/root.pass"
DB_PID=""

mkdir -p "$SECRETS_DIR" /run/mysqld
chmod 0700 "$SECRETS_DIR"

if [[ ! -s "$ROOT_PASS_FILE" ]]; then
  if [[ -n "${MARIADB_ROOT_PASSWORD:-}" ]]; then
    printf '%s' "$MARIADB_ROOT_PASSWORD" > "$ROOT_PASS_FILE"
  else
    head -c 32 /dev/urandom | od -An -tx1 | tr -d ' \n' > "$ROOT_PASS_FILE"
  fi
  chmod 0600 "$ROOT_PASS_FILE"
fi
ROOT_PASSWORD="$(cat "$ROOT_PASS_FILE")"
export MARIADB_ROOT_PASSWORD="$ROOT_PASSWORD"

cleanup() {
  local status=$?
  if [[ -n "$DB_PID" ]] && kill -0 "$DB_PID" 2>/dev/null; then
    MYSQL_PWD="$ROOT_PASSWORD" mariadb-admin --socket="$SOCKET" -uroot shutdown >/dev/null 2>&1 || \
      kill "$DB_PID" 2>/dev/null || true
    wait "$DB_PID" 2>/dev/null || true
  fi
  exit "$status"
}
trap cleanup EXIT INT TERM

# El entrypoint oficial inicializa /var/lib/mysql si es un volumen vacío.
# Los logs del motor van a un archivo para no ensuciar el menú de consola.
DB_LOG="/var/log/taxi-mariadb.log"
: > "$DB_LOG"
/usr/local/bin/docker-entrypoint.sh mariadbd --socket="$SOCKET" --bind-address=127.0.0.1 --port=3306 \
  >> "$DB_LOG" 2>&1 &
DB_PID=$!

ready=0
for _ in $(seq 1 90); do
  if MYSQL_PWD="$ROOT_PASSWORD" mariadb-admin --socket="$SOCKET" -uroot ping >/dev/null 2>&1; then
    ready=1
    break
  fi
  if ! kill -0 "$DB_PID" 2>/dev/null; then
    break
  fi
  sleep 1
done
if [[ "$ready" -ne 1 ]]; then
  echo "Error: MariaDB no arrancó dentro del contenedor." >&2
  tail -n 40 "$DB_LOG" >&2 || true
  exit 1
fi

if [[ ! -f "$APP_CONFIG" ]]; then
  echo "Preparando base de datos y cuentas de aplicación (primera ejecución)…"
  setup_args=(
    --sql-dir "$SQL_DIR"
    --host 127.0.0.1
    --port 3306
    --admin-user root
    --admin-password-file "$ROOT_PASS_FILE"
    --config-out "$APP_CONFIG"
    --config-readout "$READ_CONFIG"
    --app-host "%"
  )
  if [[ "${TAXI_SEED:-1}" == "0" ]]; then
    setup_args+=(--seed=false)
  fi
  taxi-setup "${setup_args[@]}"
else
  echo "Configuración existente encontrada; no se reconstruye la base."
fi

echo
# No usar exec: al terminar la aplicación, el trap debe apagar MariaDB.
set +e
taxi-central --config "$APP_CONFIG" "$@"
APP_STATUS=$?
set -e
exit "$APP_STATUS"
