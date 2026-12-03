#!/usr/bin/env bash
# =====================================================================
# Prueba de portabilidad en distrobox.
# Crea previamente los contenedores con:
#   distrobox create --name taxi-fedora   --image docker.io/library/fedora:44 --yes
#   distrobox create --name taxi-rocky9   --image quay.io/rockylinux/rockylinux:9 --yes
#   distrobox create --name taxi-rhel9    --image registry.access.redhat.com/ubi9/ubi:latest --yes
#   distrobox create --name taxi-mint     --image docker.io/linuxmintd/mint22.2-amd64 --yes
#   distrobox create --name taxi-opensuse --image docker.io/opensuse/leap:15.6 --yes
#
# Uso:
#   TAXI_CONFIG=<config operador> TAXI_READ_CONFIG=<config consulta> \
#   ./tests/distrobox-portabilidad.sh
# =====================================================================
set -u -o pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
TAXI_BIN="${TAXI_BIN:-$ROOT/bin/taxi-central}"
TAXI_CONFIG="${TAXI_CONFIG:-}"
TAXI_READ_CONFIG="${TAXI_READ_CONFIG:-}"
EVIDENCE_DIR="${EVIDENCE_DIR:-$ROOT/docs/evidencias}"
DISTROBOX="${DISTROBOX:-distrobox}"
BOXES="${BOXDISTROS:-taxi-fedora taxi-rocky9 taxi-rhel9 taxi-mint taxi-opensuse}"

if ! command -v "$DISTROBOX" >/dev/null 2>&1; then
  echo "distrobox no está disponible en PATH." >&2
  exit 2
fi
if [[ ! -x "$TAXI_BIN" ]]; then
  echo "No existe $TAXI_BIN. Ejecute make build." >&2
  exit 2
fi
mkdir -p "$EVIDENCE_DIR"
rm -f "$EVIDENCE_DIR"/portabilidad-taxi-*.txt "$EVIDENCE_DIR/resumen-portabilidad.txt"

# Evitar que pipefail convierta el SIGPIPE de grep -q en un falso negativo.
DISTROBOX_LIST="$("$DISTROBOX" list 2>/dev/null || true)"

CHECKS=0
FAILS=0

expect_in_file() {
  local file="$1" needle="$2" desc="$3"
  CHECKS=$((CHECKS+1))
  if grep -Fq -- "$needle" "$file"; then
    echo "  OK    $desc"
  else
    echo "  FALLO $desc"
    FAILS=$((FAILS+1))
  fi
}

for box in $BOXES; do
  if ! grep -Fq -- "$box" <<< "$DISTROBOX_LIST"; then
    echo "Omitido $box: no existe (use distrobox create según el encabezado)."
    continue
  fi
  file="$EVIDENCE_DIR/portabilidad-$box.txt"
  {
    echo "=================================================================="
    echo "Portabilidad en $box"
    echo "Fecha: $(date '+%Y-%m-%d %H:%M:%S %Z')"
    echo "Binario estático taxi-central; datos ficticios; sin contraseñas."
    echo "=================================================================="
    echo
  } > "$file"

  echo "Probando $box…"
  # La primera entrada inicializa utilidades requeridas por distrobox.
  timeout 240 "$DISTROBOX" enter "$box" -- true >> "$file" 2>&1 || true

  {
    echo "--- Sistema operativo del contenedor ---"
    timeout 60 "$DISTROBOX" enter "$box" -- sh -lc 'cat /etc/os-release | grep -E "^(PRETTY_NAME|ID|VERSION_ID)="' 2>&1 || true
    echo
    echo "--- Versión del programa ---"
    timeout 60 "$DISTROBOX" enter "$box" -- "$TAXI_BIN" --version 2>&1 || true
    echo
    echo "--- ¿Binario dinámico? ---"
    timeout 60 "$DISTROBOX" enter "$box" -- sh -lc "if command -v ldd >/dev/null 2>&1; then ldd '$TAXI_BIN' 2>&1 || true; else echo 'ldd no disponible'; fi" 2>&1 || true
    echo
    echo "--- Healthcheck de conexión (cuenta de operador) ---"
    if [[ -n "$TAXI_CONFIG" ]]; then
      timeout 90 "$DISTROBOX" enter "$box" -- "$TAXI_BIN" --config "$TAXI_CONFIG" --healthcheck 2>&1 || true
    else
      echo "Omitido: TAXI_CONFIG no definido."
    fi
    echo
    echo "--- Menú e informe con cuenta de solo consulta ---"
    if [[ -n "$TAXI_READ_CONFIG" ]]; then
      printf '6\n7\n0\n0\n' | timeout 90 "$DISTROBOX" enter "$box" -- \
        "$TAXI_BIN" --config "$TAXI_READ_CONFIG" 2>&1 || true
    else
      echo "Omitido: TAXI_READ_CONFIG no definido."
    fi
    echo
    echo "--- Resultado ---"
    echo "Si se observa TAXI_CENTRAL_OK y el menú, el binario funciona en esta distribución."
  } >> "$file" 2>&1

  expect_in_file "$file" "TAXI_CENTRAL_OK" "$box: healthcheck de MariaDB"
  expect_in_file "$file" "CONSULTA (solo lectura" "$box: RBAC de consulta"
  expect_in_file "$file" "Resumen general" "$box: menú e informes"
  expect_in_file "$file" "Hasta luego." "$box: salida limpia"
done

{
  echo "=================================================================="
  echo "Resumen de portabilidad (distrobox)"
  echo "Fecha: $(date '+%Y-%m-%d %H:%M:%S %Z')"
  echo "Comprobaciones: $CHECKS"
  echo "Fallos: $FAILS"
  echo "=================================================================="
  echo "El binario se compiló con CGO_ENABLED=0 y no depende de bibliotecas"
  echo "del sistema operativo. La base MariaDB se ejecuta fuera del contenedor"
  echo "de prueba y se accede por red local."
} > "$EVIDENCE_DIR/resumen-portabilidad.txt"

echo
echo "Comprobaciones: $CHECKS, fallos: $FAILS"
if [[ "$FAILS" -gt 0 ]]; then
  exit 1
fi
