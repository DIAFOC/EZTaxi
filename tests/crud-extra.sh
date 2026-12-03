#!/usr/bin/env bash
# Verificación funcional adicional de CRUD (no forma parte de P01–P23):
# actualizaciones de cliente/conductor/vehículo/solicitud, retiro/reactivación
# de cliente, cambio de disponibilidad y conservación de tarifa.
# Requiere datos del seed (IDs fijos 1, 2, 3 y 7) y no debe ejecutarse dos veces
# sin volver a preparar la base, porque algunos valores ya estarían actualizados.
set -u -o pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
TAXI_BIN="${TAXI_BIN:-$ROOT/bin/taxi-central}"
TAXI_CONFIG="${TAXI_CONFIG:-}"
EVIDENCE_DIR="${EVIDENCE_DIR:-$ROOT/docs/evidencias}"
FILE="$EVIDENCE_DIR/crud-extra.txt"

if [[ -z "$TAXI_CONFIG" || ! -f "$TAXI_CONFIG" ]]; then
  echo "Falta TAXI_CONFIG." >&2
  exit 2
fi
mkdir -p "$EVIDENCE_DIR"
CHECKS=0
FAILS=0

expect() {
  local needle="$1" desc="$2"
  CHECKS=$((CHECKS+1))
  if grep -Fq -- "$needle" "$FILE"; then
    echo "  OK    $desc"
  else
    echo "  FALLO $desc"
    FAILS=$((FAILS+1))
  fi
}

run_app() {
  "$TAXI_BIN" --config "$TAXI_CONFIG" >> "$FILE" 2>&1 || true
}

header() {
  echo >> "$FILE"
  echo "--- $1 ---" >> "$FILE"
}

{
  echo "=================================================================="
  echo "CRUD adicional: actualizaciones, retiro/reactivación y tarifa"
  echo "Fecha: $(date '+%Y-%m-%d %H:%M:%S %Z')"
  echo "Datos ficticios; sin contraseñas."
  echo "=================================================================="
} > "$FILE"

header "Actualizar cliente 1 (dirección) y consultarlo"
run_app <<'EOF'
1
3
1


Calle Actualizada 1
s
1
Ana López
n
0
0
EOF
expect "Cliente actualizado." "Procedimiento de actualización de cliente"
expect "Calle Actualizada 1" "Dirección modificada visible"

header "Retirar y reactivar cliente 3 (con historial)"
run_app <<'EOF'
1
4
3
Motivo CRUD extra
s
0
0
EOF
expect "retirado; historial conservado" "Retiro lógico de cliente"
header "Reactivar cliente 3"
run_app <<'EOF'
1
5
3
s
0
0
EOF
expect "Cliente 3 reactivado." "Reactivación de cliente"

header "Actualizar conductor 1 y cambiar disponibilidad"
run_app <<'EOF'
2
3
1

5552000099

s
0
2
4
1
2
4
1
1
0
0
EOF
expect "Conductor actualizado." "Procedimiento de actualización de conductor"
expect "Disponibilidad actualizada" "Cambio manual de disponibilidad"

header "Actualizar vehículo 1 y consultarlo"
run_app <<'EOF'
3
3
1


Versa Actualizado
4
s
1
ABC1234
n
0
0
EOF
expect "Vehículo actualizado." "Procedimiento de actualización de vehículo"
expect "Versa Actualizado" "Modelo modificado visible"

header "Cambiar tarifa de referencia 3 a 260 y verificar viaje histórico 2"
run_app <<'EOF'
7
3
3

260
s
s
0
4
3
2
0
0
EOF
expect "Tarifa actualizada." "Actualización de tarifa de referencia"
expect "Tarifa acordada:    \$250.00" "El viaje histórico conserva 250.00 pese al cambio"

header "Editar solicitud 7 (aún no asignada)"
run_app <<'EOF'
4
8
7

Origen CRUD extra





s
0
0
EOF
expect "Solicitud actualizada." "Procedimiento de actualización de solicitud"
expect "Origen CRUD extra" "Solicitud editada visible"

{
  echo
  echo "Comprobaciones: $CHECKS"
  echo "Fallos: $FAILS"
} >> "$FILE"

echo "Comprobaciones: $CHECKS, fallos: $FAILS"
if [[ "$FAILS" -gt 0 ]]; then
  exit 1
fi
