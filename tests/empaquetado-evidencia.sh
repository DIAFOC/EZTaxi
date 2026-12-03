#!/usr/bin/env bash
# Recolecta evidencia de empaquetado OCI y AppImage sin mostrar secretos.
# Requisitos: imagen localhost/taxi-central:1.0.0 construida y AppImage en dist/.
set -u -o pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
EVID="$ROOT/docs/evidencias/empaquetado.txt"
IMAGE="${IMAGE:-localhost/taxi-central:1.0.0}"
APPIMAGE="$(ls "$ROOT"/dist/TaxiCentral-*-x86_64.AppImage 2>/dev/null | head -1 || true)"
TAXI_CONFIG="${TAXI_CONFIG:-}"
DISTROBOX_BIN="${DISTROBOX:-$(command -v distrobox 2>/dev/null || true)}"

mkdir -p "$ROOT/docs/evidencias"
{
  echo "=================================================================="
  echo "Evidencia de empaquetado: binario estático, OCI y AppImage"
  echo "Fecha: $(date '+%Y-%m-%d %H:%M:%S %Z')"
  echo "Datos ficticios; no se muestran contraseñas."
  echo "=================================================================="
  echo
  echo "--- Binario estático ---"
  file "$ROOT/bin/taxi-central"
  echo
  echo "--- Imagen OCI disponible ---"
  podman images --format 'table {{.Repository}}:{{.Tag}}\t{{.Size}}\t{{.ID}}' | grep -E 'REPOSITORY|taxi-central' || true
  echo
} > "$EVID"

echo "Primera ejecución de la imagen OCI (volúmenes nuevos)…" | tee -a "$EVID"
podman volume rm -f taxi-evidence-mysql taxi-evidence-conf >/dev/null 2>&1 || true
podman run --rm \
  -v taxi-evidence-mysql:/var/lib/mysql \
  -v taxi-evidence-conf:/var/lib/taxi-central \
  "$IMAGE" --healthcheck 2>&1 \
  | grep -E 'Preparando|Preparación completada|Base de datos:|Usuario (operador|consulta):|Configuración|verificación:|TAXI_CENTRAL_OK' >> "$EVID" || true

{
  echo
  echo "--- Segunda ejecución (persistencia de volúmenes; sin reconstrucción) ---"
} >> "$EVID"
printf '6\n7\n0\n0\n' | podman run --rm -i \
  -v taxi-evidence-mysql:/var/lib/mysql \
  -v taxi-evidence-conf:/var/lib/taxi-central \
  "$IMAGE" 2>&1 \
  | grep -E 'Configuración existente|Resumen general|Clientes activos|Conductores activos|Vehículos activos|Ingresos de hoy|Hasta luego' >> "$EVID" || true

{
  echo
  echo "--- AppImage del cliente ---"
} >> "$EVID"
if [[ -n "$APPIMAGE" ]]; then
  ls -lh "$APPIMAGE" >> "$EVID"
  "$APPIMAGE" --appimage-extract-and-run --version >> "$EVID" 2>&1 || true
  if [[ -n "$TAXI_CONFIG" ]]; then
    "$APPIMAGE" --appimage-extract-and-run --config "$TAXI_CONFIG" --healthcheck >> "$EVID" 2>&1 || true
  else
    echo "Healthcheck omitido: TAXI_CONFIG no definido." >> "$EVID"
  fi
  if [[ -n "$DISTROBOX_BIN" ]]; then
    DISTROBOX_LIST="$("$DISTROBOX_BIN" list 2>/dev/null || true)"
  else
    DISTROBOX_LIST=""
  fi
  if [[ -n "$DISTROBOX_BIN" ]] && grep -Fq 'taxi-fedora' <<< "$DISTROBOX_LIST"; then
    echo "--- AppImage dentro de distrobox Fedora 44 ---" >> "$EVID"
    "$DISTROBOX_BIN" enter taxi-fedora -- "$APPIMAGE" --appimage-extract-and-run --version >> "$EVID" 2>&1 || true
  fi
else
  echo "No se encontró AppImage en dist/." >> "$EVID"
fi

{
  echo
  echo "--- Resultado ---"
  echo "La imagen OCI incluye app + MariaDB y prepara la base en la primera ejecución."
  echo "La AppImage es solo el cliente estático; requiere MariaDB y configuración externa."
} >> "$EVID"

podman volume rm -f taxi-evidence-mysql taxi-evidence-conf >/dev/null 2>&1 || true
echo "Evidencia escrita en $EVID"
