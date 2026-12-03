#!/usr/bin/env bash
# =====================================================================
# Matriz de pruebas P01–P23 del Sitio de Taxis Central.
#
# PRERREQUISITO: base recién preparada con datos de ejemplo:
#   TAXI_DB_ADMIN_PASSWORD=... ./bin/taxi-setup --reset --seed \
#     --config-out <config> --config-readout <read-config>
#
# USO:
#   TAXI_CONFIG=/ruta/config.env \
#   TAXI_READ_CONFIG=/ruta/consulta.env \
#   ./tests/matriz-pruebas.sh
#
# Las evidencias se escriben en docs/evidencias/ y no contienen
# contraseñas. Todos los datos son ficticios.
# =====================================================================
set -u -o pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
TAXI_BIN="${TAXI_BIN:-$ROOT/bin/taxi-central}"
PRIVPROBE_BIN="${PRIVPROBE_BIN:-$ROOT/bin/taxi-privprobe}"
TAXI_CONFIG="${TAXI_CONFIG:-}"
TAXI_READ_CONFIG="${TAXI_READ_CONFIG:-}"
EVIDENCE_DIR="${EVIDENCE_DIR:-$ROOT/docs/evidencias}"

if [[ -z "$TAXI_CONFIG" || ! -f "$TAXI_CONFIG" ]]; then
  echo "Falta TAXI_CONFIG con la configuración del operador." >&2
  exit 2
fi
if [[ -z "$TAXI_READ_CONFIG" || ! -f "$TAXI_READ_CONFIG" ]]; then
  echo "Falta TAXI_READ_CONFIG con la configuración de consulta." >&2
  exit 2
fi
if [[ ! -x "$TAXI_BIN" ]]; then
  echo "No existe el binario $TAXI_BIN" >&2
  exit 2
fi
mkdir -p "$EVIDENCE_DIR"
rm -f "$EVIDENCE_DIR"/P*.txt "$EVIDENCE_DIR/resumen-ejecucion.txt"

CHECKS=0
FAILS=0

header() {
  local file="$1" title="$2"
  {
    echo "=================================================================="
    echo "$file — $title"
    echo "Fecha de ejecución: $(date '+%Y-%m-%d %H:%M:%S %Z')"
    echo "Datos ficticios. No se muestran contraseñas ni credenciales."
    echo "=================================================================="
    echo
  } > "$EVIDENCE_DIR/$file.txt"
}

subheader() {
  echo >> "$EVIDENCE_DIR/$1.txt"
  echo "--- $2 ---" >> "$EVIDENCE_DIR/$1.txt"
}

run_app() {
  local file="$1"; shift
  "$TAXI_BIN" --config "$TAXI_CONFIG" "$@" >> "$EVIDENCE_DIR/$file.txt" 2>&1 || true
}

run_read_app() {
  local file="$1"; shift
  "$TAXI_BIN" --config "$TAXI_READ_CONFIG" "$@" >> "$EVIDENCE_DIR/$file.txt" 2>&1 || true
}

healthcheck() {
  local file="$1"
  "$TAXI_BIN" --config "$TAXI_CONFIG" --healthcheck >> "$EVIDENCE_DIR/$file.txt" 2>&1 || true
}

expect_contains() {
  local file="$1" needle="$2" desc="$3"
  CHECKS=$((CHECKS+1))
  if grep -Fq -- "$needle" "$EVIDENCE_DIR/$file.txt"; then
    echo "  OK    $desc"
  else
    echo "  FALLO $desc (no se encontró: $needle)"
    FAILS=$((FAILS+1))
  fi
}

expect_not_contains() {
  local file="$1" needle="$2" desc="$3"
  CHECKS=$((CHECKS+1))
  if grep -Fq -- "$needle" "$EVIDENCE_DIR/$file.txt"; then
    echo "  FALLO $desc (se encontró algo no esperado: $needle)"
    FAILS=$((FAILS+1))
  else
    echo "  OK    $desc"
  fi
}

ids_for() {
  local file="$1" regex="$2"
  grep -oE "$regex" "$EVIDENCE_DIR/$file.txt" | grep -oE '[0-9]+' || true
}

echo "Ejecutando matriz P01–P23…"
echo

# ---------------------------------------------------------------------
# P01 — conexión y menú inicial
# ---------------------------------------------------------------------
header P01 "P01 Inicio con configuración y menú inicial"
healthcheck P01
subheader P01 "Inicio interactivo y salida"
run_app P01 <<'EOF'
0
EOF
expect_contains P01 "TAXI_CENTRAL_OK" "El programa conecta y responde el healthcheck"
expect_contains P01 "SITIO DE TAXIS CENTRAL" "Se muestra el menú inicial"
expect_contains P01 "taxi_operador@" "La cuenta de aplicación es taxi_operador"
expect_not_contains P01 "root@" "La aplicación no usa root"
expect_not_contains P01 "TAXI_DB_PASSWORD" "No se expone la contraseña"

# ---------------------------------------------------------------------
# P02 — privilegios mínimos y RBAC
# ---------------------------------------------------------------------
header P02 "P02 Permisos de la cuenta de aplicación y RBAC"
"$PRIVPROBE_BIN" --config "$TAXI_CONFIG" --read-config "$TAXI_READ_CONFIG" \
  >> "$EVIDENCE_DIR/P02.txt" 2>&1 || true
expect_contains P02 "Resultado: privilegios mínimos verificados." "Privilegios mínimos verificados"
expect_contains P02 "lectura directa de tabla base denegada" "Sin acceso directo a tablas"
expect_contains P02 "CREATE DATABASE denegada" "Sin privilegios administrativos"
expect_contains P02 "acceso a la base mysql denegado" "Sin acceso a otra base"
expect_contains P02 "ejecución de procedimientos de escritura denegada para consulta" "RBAC de solo lectura"

# ---------------------------------------------------------------------
# P03 — alta y consulta de cliente
# ---------------------------------------------------------------------
header P03 "P03 Registrar cliente y consultarlo"
run_app P03 <<'EOF'
1
2
Cliente Prueba P03
5559001003
Calle Prueba 3
s
1
5559001003
n
0
0
EOF
expect_contains P03 "Cliente registrado con ID" "Cliente guardado una sola vez"
expect_contains P03 "Cliente Prueba P03" "Cliente localizable por teléfono"
expect_contains P03 "5559001003" "Teléfono visible en la consulta"
CLIENTE_ID="$(ids_for P03 'Cliente registrado con ID [0-9]+' | head -1)"
if [[ -z "${CLIENTE_ID:-}" ]]; then
  echo "  FALLO no se pudo extraer el ID del cliente P03"; FAILS=$((FAILS+1))
fi

# ---------------------------------------------------------------------
# P04 — cliente incompleto
# ---------------------------------------------------------------------
header P04 "P04 Cliente sin dato obligatorio válido"
subheader P04 "Alta con teléfono inválido"
run_app P04 <<'EOF'
1
2
Cliente Incompleto P04
123
0
0
EOF
subheader P04 "Búsqueda posterior: el registro no debe existir"
run_app P04 <<'EOF'
1
1
Incompleto
n
0
0
EOF
expect_contains P04 "teléfono debe contener entre 7 y 15 dígitos" "Se rechaza el dato obligatorio inválido"
expect_contains P04 "No hay clientes que coincidan." "No se guardó el cliente incompleto"

# ---------------------------------------------------------------------
# P05 — alta de conductor y vehículo
# ---------------------------------------------------------------------
header P05 "P05 Alta de conductor y vehículo válidos"
run_app P05 <<'EOF'
2
2
Conductor Prueba P05
5559002005
LIC-P05-01
s
0
3
2
TST-9012
Nissan
Prueba P05
4
s
0
0
EOF
expect_contains P05 "Conductor registrado con ID" "Conductor guardado"
expect_contains P05 "LIC-P05-01" "Licencia registrada"
expect_contains P05 "Vehículo registrado con ID" "Vehículo guardado"
expect_contains P05 "TST9012" "Placa normalizada y visible"
DRIVER_ID="$(ids_for P05 'Conductor registrado con ID [0-9]+' | head -1)"
VEHICLE_ID="$(ids_for P05 'Vehículo registrado con ID [0-9]+' | head -1)"
if [[ -z "${DRIVER_ID:-}" || -z "${VEHICLE_ID:-}" ]]; then
  echo "  FALLO no se pudieron extraer los IDs de P05"; FAILS=$((FAILS+1))
fi

# ---------------------------------------------------------------------
# P06 — placa duplicada y capacidad inválida
# ---------------------------------------------------------------------
header P06 "P06 Placa duplicada y capacidad inválida"
subheader P06 "Intento de registrar un segundo vehículo activo con placa TST9012"
run_app P06 <<'EOF'
3
2
TST-9012
Nissan
Duplicado P06
4
s
0
0
EOF
subheader P06 "Intento con capacidad 9"
run_app P06 <<'EOF'
3
2
NUE5678
Nissan
Capacidad P06
9
0
0
EOF
subheader P06 "Búsqueda del vehículo inválido"
run_app P06 <<'EOF'
3
1
NUE5678
n
0
0
EOF
expect_contains P06 "Ya existe un vehículo activo con esa placa." "Se rechaza la placa duplicada"
expect_contains P06 "capacidad debe estar entre 1 y 8" "Se rechaza la capacidad inválida"
expect_contains P06 "No hay vehículos que coincidan." "No se guardó el vehículo inválido"

# ---------------------------------------------------------------------
# P07 — solicitud inmediata ocasional y programada
# ---------------------------------------------------------------------
header P07 "P07 Solicitud inmediata ocasional y solicitud programada"
run_app P07 <<'EOF'
4
1
0
5559007007
Origen P07 inmediato
Destino P07 inmediato
2
1
1

s
1
4

Origen P07 programado
Destino P07 programado
3
2
2099-01-01 10:00
3

s
0
0
EOF
expect_contains P07 "Solicitud registrada con ID" "Se registran las solicitudes"
expect_contains P07 "OCASIONAL" "La solicitud inmediata puede existir sin cliente permanente"
expect_contains P07 "PROGRAMADO" "La solicitud programada conserva su modalidad"
expect_contains P07 "Carlos Ramírez Soto" "La solicitud programada usa cliente registrado"
TRIP_IMM="$(ids_for P07 'Solicitud registrada con ID [0-9]+' | sed -n '1p')"
TRIP_SCHED="$(ids_for P07 'Solicitud registrada con ID [0-9]+' | sed -n '2p')"
if [[ -z "${TRIP_IMM:-}" || -z "${TRIP_SCHED:-}" ]]; then
  echo "  FALLO no se pudieron extraer los IDs de P07"; FAILS=$((FAILS+1))
fi

# ---------------------------------------------------------------------
# P08 — solicitud incompleta
# ---------------------------------------------------------------------
header P08 "P08 Solicitud con datos incompletos/inválidos"
run_app P08 <<'EOF'
4
1
0
5559008008
A
Destino P08
1
1
1

s
0
0
EOF
subheader P08 "Búsqueda por el contacto; no debe existir el viaje"
run_app P08 <<'EOF'
4
2
1
5559008008




0
0
EOF
expect_contains P08 "El origen es obligatorio (entre 3 y 200 caracteres)." "La base rechaza el origen inválido"
expect_contains P08 "No hay viajes que coincidan." "No se guarda la solicitud incompleta"

# ---------------------------------------------------------------------
# P09 — asignación válida
# ---------------------------------------------------------------------
header P09 "P09 Asignación de conductor y vehículo disponibles"
run_app P09 <<EOF
4
4
${TRIP_IMM:-0}
${DRIVER_ID:-0}
${VEHICLE_ID:-0}
s
0
0
EOF
expect_contains P09 "Viaje asignado." "La asignación queda registrada"
expect_contains P09 "ASIGNADO" "El viaje cambia a ASIGNADO"
expect_contains P09 "Nissan Prueba P05" "El vehículo asignado aparece en el detalle"
expect_contains P09 "Conductor Prueba P05" "El conductor asignado aparece en el detalle"
subheader P09 "Disponibilidad registrada en la vista"
run_app P09 <<'EOF'
2
1
Conductor Prueba P05
n
0
0
EOF
expect_contains P09 "PRÓX. ASIGNACIÓN" "La vista muestra la asignación próxima del conductor"
expect_contains P09 "TST9012" "La vista del conductor muestra su viaje asignado"

# ---------------------------------------------------------------------
# P10 — recursos no disponibles o capacidad insuficiente
# ---------------------------------------------------------------------
header P10 "P10 Asignación rechazada por capacidad o indisponibilidad"
subheader P10 "Vehículo de capacidad 2 para viaje de 3 pasajeros"
run_app P10 <<EOF
4
4
${TRIP_SCHED:-0}
${DRIVER_ID:-0}
7
s
0
EOF
subheader P10 "Conductor ocupado (conductor 4 en viaje en curso)"
run_app P10 <<EOF
4
4
${TRIP_SCHED:-0}
4
${VEHICLE_ID:-0}
s
0
EOF
subheader P10 "El viaje permanece SOLICITADO y sin asignación"
run_app P10 <<EOF
4
3
${TRIP_SCHED:-0}
0
0
EOF
expect_contains P10 "capacidad suficiente" "Se rechaza la capacidad insuficiente"
expect_contains P10 "conductor no está disponible" "Se rechaza el conductor no disponible"
expect_contains P10 "SOLICITADO" "El viaje no cambia de estado"
expect_contains P10 "SIN ASIGNAR" "El viaje no obtiene recursos parciales"

# ---------------------------------------------------------------------
# P11 — traslape de 60 minutos
# ---------------------------------------------------------------------
header P11 "P11 Segundo viaje traslapado para el mismo conductor/vehículo"
run_app P11 <<'EOF'
4
1
0
5559001101
Origen P11 A
Destino P11 A
1
2
2099-01-02 10:00
1

s
1
0
5559001102
Origen P11 B
Destino P11 B
1
2
2099-01-02 10:30
1

s
0
0
EOF
TRIP_A="$(ids_for P11 'Solicitud registrada con ID [0-9]+' | sed -n '1p')"
TRIP_B="$(ids_for P11 'Solicitud registrada con ID [0-9]+' | sed -n '2p')"
subheader P11 "Asignar el primer viaje"
run_app P11 <<EOF
4
4
${TRIP_A:-0}
${DRIVER_ID:-0}
${VEHICLE_ID:-0}
s
0
EOF
subheader P11 "Asignar el segundo viaje con traslape de 30 minutos"
run_app P11 <<EOF
4
4
${TRIP_B:-0}
${DRIVER_ID:-0}
${VEHICLE_ID:-0}
s
0
EOF
subheader P11 "El segundo viaje permanece SOLICITADO"
run_app P11 <<EOF
4
3
${TRIP_B:-0}
0
0
EOF
expect_contains P11 "traslapa (ventana de 60 min)" "Se detecta el traslape"
expect_contains P11 "SIN ASIGNAR" "El segundo viaje no se asigna"

# ---------------------------------------------------------------------
# P12 — transiciones de estado
# ---------------------------------------------------------------------
header P12 "P12 Flujo de estados y transiciones inválidas"
subheader P12 "Intento de completar un viaje ASIGNADO sin iniciar"
run_app P12 <<EOF
4
6
${TRIP_IMM:-0}
s
0
EOF
subheader P12 "Inicio válido: ASIGNADO → EN_CURSO"
run_app P12 <<EOF
4
5
${TRIP_IMM:-0}
s
0
EOF
subheader P12 "Trigger de disponibilidad: conductor en viaje"
run_app P12 <<'EOF'
2
1
Conductor Prueba P05
n
0
0
EOF
subheader P12 "Trigger de disponibilidad: vehículo en viaje"
run_app P12 <<'EOF'
3
1
TST9012
n
0
0
EOF
subheader P12 "Completar: EN_CURSO → COMPLETADO"
run_app P12 <<EOF
4
6
${TRIP_IMM:-0}
s
0
EOF
subheader P12 "Intento de iniciar un viaje cancelado"
run_app P12 <<'EOF'
4
5
8
s
0
EOF
expect_contains P12 "Solo un viaje EN_CURSO puede completarse." "Se rechaza saltar una etapa"
expect_contains P12 "EN_CURSO" "Se permite la transición a EN CURSO"
expect_contains P12 "EN VIAJE" "El trigger marca al conductor en viaje"
expect_contains P12 "COMPLETADO" "Se permite completar el viaje"
expect_contains P12 "Solo un viaje ASIGNADO puede pasar a EN_CURSO." "Se rechaza avanzar un viaje cancelado/solicitado"

# ---------------------------------------------------------------------
# P13 — detalle desde la vista
# ---------------------------------------------------------------------
header P13 "P13 Detalle completo de un viaje"
run_app P13 <<'EOF'
4
3
1
0
0
EOF
expect_contains P13 "Cliente:" "Incluye cliente"
expect_contains P13 "Origen:" "Incluye origen"
expect_contains P13 "Destino:" "Incluye destino"
expect_contains P13 "Conductor:" "Incluye conductor"
expect_contains P13 "Vehículo:" "Incluye vehículo"
expect_contains P13 "Tarifa acordada:" "Incluye tarifa"
expect_contains P13 "Pago:" "Incluye pago"
expect_contains P13 "Total cobrado:" "Incluye total por función"

# ---------------------------------------------------------------------
# P14 — pago único y trigger
# ---------------------------------------------------------------------
header P14 "P14 Pago exacto de viaje completado y trigger pagado"
subheader P14 "Antes del pago"
run_app P14 <<'EOF'
4
3
3
0
EOF
subheader P14 "Registrar pago exacto"
run_app P14 <<'EOF'
5
2
3

1
s
0
0
EOF
expect_contains P14 "Pago registrado. El trigger marcó el viaje como pagado." "Pago único registrado"
expect_contains P14 "PAGADO" "El viaje queda marcado pagado"
expect_contains P14 "180.00" "Importe correcto"

# ---------------------------------------------------------------------
# P15 — pagos inválidos
# ---------------------------------------------------------------------
header P15 "P15 Pagos inválidos: inexistente, cancelado, no completado, importe distinto, duplicado"
subheader P15 "Viaje inexistente"
run_app P15 <<'EOF'
5
2
999999
0
0
EOF
subheader P15 "Viaje cancelado 8"
run_app P15 <<'EOF'
5
2
8

1
s
0
0
EOF
subheader P15 "Viaje solicitado 7 (no completado)"
run_app P15 <<'EOF'
5
2
7

1
s
0
0
EOF
subheader P15 "Importe distinto de la tarifa (viaje 10, tarifa 250)"
run_app P15 <<'EOF'
5
2
10
100
1
s
0
0
EOF
subheader P15 "Segundo pago del viaje 3"
run_app P15 <<'EOF'
5
2
3

1
s
0
0
EOF
expect_contains P15 "no existe el registro solicitado" "Pago inexistente rechazado"
expect_contains P15 "Solo se puede pagar un viaje COMPLETADO." "Pago cancelado/no completado rechazado"
expect_contains P15 "El importe debe ser exactamente igual a la tarifa acordada." "Importe distinto rechazado"
expect_contains P15 "ya tiene un pago registrado" "Segundo pago rechazado"
subheader P15 "Verificación: viaje 10 sigue sin pago"
run_app P15 <<'EOF'
4
3
10
0
0
EOF
expect_contains P15 "PENDIENTE DE COBRO" "El viaje con importe inválido sigue pendiente"

# ---------------------------------------------------------------------
# P16 — pago de viaje no completado
# ---------------------------------------------------------------------
header P16 "P16 Pago de viaje no completado"
run_app P16 <<'EOF'
5
2
4

1
s
0
0
EOF
subheader P16 "El viaje 4 sigue ASIGNADO y sin pago"
run_app P16 <<'EOF'
4
3
4
0
0
EOF
expect_contains P16 "Solo se puede pagar un viaje COMPLETADO." "Pago rechazado"
expect_contains P16 "ASIGNADO" "El viaje conserva su estado"
expect_contains P16 "sin pago registrado" "El viaje no queda marcado pagado"

# ---------------------------------------------------------------------
# P17 — funciones almacenadas contra cálculo manual
# ---------------------------------------------------------------------
header P17 "P17 Funciones: total por viaje e ingresos por periodo"
subheader P17 "Ingresos en periodo amplio (manual: 150 + 250 + 150 + 180 = 730)"
run_app P17 <<'EOF'
6
5
1900-01-01
2100-12-31
0
0
EOF
subheader P17 "Periodo sin pagos (debe ser 0.00)"
run_app P17 <<'EOF'
6
5
1900-01-01
1900-01-02
0
0
EOF
subheader P17 "Total cobrado por viaje 1 (150.00) y viaje 3 (180.00)"
run_app P17 <<'EOF'
4
3
1
3
3
0
0
EOF
expect_contains P17 "fn_ingresos_periodo: \$730.00" "Suma del periodo correcta"
expect_contains P17 "El total es 0.00 porque no hay pagos en el periodo." "Periodo vacío devuelve cero"
expect_contains P17 "Total cobrado:      \$150.00" "Total del viaje 1 correcto"
expect_contains P17 "Total cobrado:      \$180.00" "Total del viaje 3 correcto"

# ---------------------------------------------------------------------
# P18 — informes del menú
# ---------------------------------------------------------------------
header P18 "P18 Viajes pendientes, en curso, pendientes de cobro e ingresos"
subheader P18 "Pendientes de asignación"
run_app P18 <<'EOF'
6
1
0
0
EOF
subheader P18 "En curso"
run_app P18 <<'EOF'
6
2
0
0
EOF
subheader P18 "Pendientes de cobro"
run_app P18 <<'EOF'
6
3
0
0
EOF
subheader P18 "Ingresos por intervalo"
run_app P18 <<'EOF'
6
5
1900-01-01
2100-12-31
0
0
EOF
expect_contains P18 "vw_viajes_pendientes_asignacion" "Informe de pendientes usa la vista"
expect_contains P18 "vw_viajes_en_curso" "Informe en curso usa la vista"
expect_contains P18 "vw_viajes_pendientes_cobro" "Informe de cobro usa la vista"
expect_contains P18 "fn_ingresos_periodo: \$730.00" "Informe de ingresos usa la función"
expect_contains P18 "EN_CURSO" "Aparecen los viajes en curso"

# ---------------------------------------------------------------------
# P19 — viajes e ingresos por conductor
# ---------------------------------------------------------------------
header P19 "P19 Viajes e ingresos por conductor en un periodo"
run_app P19 <<'EOF'
6
6
1900-01-01
2100-12-31
0
0
EOF
expect_contains P19 "VIAJES (VISTA)" "El informe muestra el conteo desde la vista"
expect_contains P19 "VIAJES (FUNCIÓN)" "El informe usa la función almacenada"
expect_contains P19 "Luis Alberto Torres" "Incluye conductores con historial"
expect_contains P19 "Conductor Prueba P05" "Incluye al conductor de la prueba"
expect_contains P19 "COBRADO (FUNCIÓN)" "Los ingresos se obtienen por función"

# ---------------------------------------------------------------------
# P20 — retiro con historial y bloqueo de nuevas asignaciones
# ---------------------------------------------------------------------
header P20 "P20 Retiro de conductor/vehículo con historial"
subheader P20 "Retirar conductor 2 y vehículo 2 (con viajes históricos)"
run_app P20 <<'EOF'
2
5
2
Motivo P20
s
0
3
5
2
Motivo P20
s
0
0
EOF
subheader P20 "Historial del conductor retirado"
run_app P20 <<'EOF'
2
7
2
n
0
0
EOF
subheader P20 "Historial del vehículo retirado"
run_app P20 <<'EOF'
3
7
2
0
0
EOF
subheader P20 "Intento de asignar nuevo viaje al conductor retirado"
run_app P20 <<EOF
4
4
${TRIP_SCHED:-0}
2
${VEHICLE_ID:-0}
s
0
EOF
subheader P20 "Intento de asignar nuevo viaje al vehículo retirado"
run_app P20 <<EOF
4
4
${TRIP_SCHED:-0}
${DRIVER_ID:-0}
2
s
0
0
EOF
expect_contains P20 "retirado; historial conservado" "El retiro conserva historial"
expect_contains P20 "Historial de Rosa Elena Vargas" "El historial sigue consultable"
expect_contains P20 "COMPLETADO" "Los viajes históricos permanecen"
expect_contains P20 "conductor está retirado" "No se permiten nuevas asignaciones al conductor retirado"
expect_contains P20 "vehículo está retirado" "No se permiten nuevas asignaciones al vehículo retirado"

# ---------------------------------------------------------------------
# P21 — error sin datos parciales
# ---------------------------------------------------------------------
header P21 "P21 Error simulado sin datos parciales"
subheader P21 "Falla de capacidad en asignación"
run_app P21 <<EOF
4
4
${TRIP_SCHED:-0}
${DRIVER_ID:-0}
7
s
0
EOF
subheader P21 "El viaje sigue SOLICITADO y sin asignación"
run_app P21 <<EOF
4
3
${TRIP_SCHED:-0}
0
0
EOF
subheader P21 "Falla de importe en pago del viaje 10"
run_app P21 <<'EOF'
5
2
10
100
1
s
0
EOF
subheader P21 "El viaje 10 sigue pendiente de cobro y sin pago"
run_app P21 <<'EOF'
4
3
10
0
0
EOF
expect_contains P21 "capacidad suficiente" "Error de asignación informado"
expect_contains P21 "SIN ASIGNAR" "No queda asignación parcial"
expect_contains P21 "importe debe ser exactamente igual" "Error de pago informado"
expect_contains P21 "PENDIENTE DE COBRO" "No queda pago parcial ni viaje falsamente pagado"

# ---------------------------------------------------------------------
# P22 — manejo seguro de comillas/caracteres especiales
# ---------------------------------------------------------------------
header P22 "P22 Búsqueda con comillas y captura con caracteres inesperados"
subheader P22 "Búsqueda con intento de inyección"
run_app P22 <<'EOF'
1
1
' OR 1=1 --
n
0
0
EOF
subheader P22 "Alta de cliente con apóstrofo y comillas"
run_app P22 <<'EOF'
1
2
O'Reilly "P22"
5559002200
Calle "Comillas" 22
s
0
0
EOF
expect_contains P22 "No hay clientes que coincidan." "La cadena especial no altera la consulta"
expect_contains P22 "Cliente registrado con ID" "Los datos con comillas se guardan de forma segura"
expect_contains P22 "O'Reilly \"P22\"" "Los caracteres se conservan literalmente"

# ---------------------------------------------------------------------
# P23 — persistencia tras reiniciar
# ---------------------------------------------------------------------
header P23 "P23 Persistencia después de salir y reiniciar"
subheader P23 "Nueva ejecución: consultar viaje pagado y pagos"
run_app P23 <<'EOF'
4
3
3
0
5
3


0
0
EOF
expect_contains P23 "PAGADO" "El viaje pagado persiste"
expect_contains P23 "180.00" "El pago persiste"
expect_contains P23 "EFECTIVO" "El método de pago persiste"

# ---------------------------------------------------------------------
# Resumen
# ---------------------------------------------------------------------
{
  echo "=================================================================="
  echo "Resumen de ejecución de la matriz P01–P23"
  echo "Fecha: $(date '+%Y-%m-%d %H:%M:%S %Z')"
  echo "Comprobaciones: $CHECKS"
  echo "Fallos: $FAILS"
  echo "=================================================================="
  echo "Evidencias: archivos P01.txt a P23.txt en este mismo directorio."
  echo "No se incluyen contraseñas; todos los datos son ficticios."
} > "$EVIDENCE_DIR/resumen-ejecucion.txt"

echo
echo "Comprobaciones: $CHECKS, fallos: $FAILS"
echo "Evidencias en: $EVIDENCE_DIR"
if [[ "$FAILS" -gt 0 ]]; then
  exit 1
fi
