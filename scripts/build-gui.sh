#!/usr/bin/env bash
# Compila la GUI nativa. Intenta el host actual y, si faltan encabezados
# gráficos, usa un contenedor Go genérico (sin depender de Rocky).
set -Eeuo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
VERSION="${VERSION:-1.1.0}"
OUT="$ROOT/bin/taxi-central-gui"
GO="${GO:-go}"
IMAGE="${GUI_BUILD_IMAGE:-docker.io/library/golang:1.26}"

cd "$ROOT"
mkdir -p "$ROOT/bin"

echo "Compilando GUI nativa en el host…"
if command -v "$GO" >/dev/null 2>&1; then
  if CGO_ENABLED=1 "$GO" build -trimpath \
    -ldflags="-s -w -X main.version=$VERSION" \
    -o "$OUT" ./cmd/taxi-central-gui; then
    echo "GUI compilada: $OUT"
    exit 0
  fi
  echo "La compilación nativa falló; se usará un contenedor de respaldo." >&2
fi

if ! command -v podman >/dev/null 2>&1; then
  echo "No se pudo compilar la GUI y podman no está disponible." >&2
  echo "Instale las dependencias de desarrollo de Fyne para su distribución:" >&2
  echo "  Fedora/Rocky/RHEL: sudo dnf install golang gcc gcc-c++ make pkg-config mesa-libGL-devel libX11-devel libXrandr-devel libXxf86vm-devel libXi-devel libXcursor-devel libXinerama-devel wayland-devel libxkbcommon-devel" >&2
  echo "  Mint/Ubuntu: sudo apt install golang gcc g++ make pkg-config libgl1-mesa-dev libx11-dev libxrandr-dev libxxf86vm-dev libxi-dev libxcursor-dev libxinerama-dev libwayland-dev libxkbcommon-dev" >&2
  echo "  openSUSE: sudo zypper install go gcc gcc-c++ make pkg-config Mesa-libGL-devel libX11-devel libXrandr-devel libXxf86vm-devel libXi-devel libXcursor-devel libXinerama-devel wayland-devel libxkbcommon-devel" >&2
  exit 1
fi

echo "Compilando GUI en contenedor $IMAGE…"
podman run --rm \
  -v "$ROOT":/src:Z -w /src \
  "$IMAGE" sh -lc "
    apt-get update >/dev/null
    apt-get install -y --no-install-recommends \
      gcc g++ make pkg-config libgl1-mesa-dev libx11-dev libxrandr-dev \
      libxxf86vm-dev libxi-dev libxcursor-dev libxinerama-dev \
      libwayland-dev libxkbcommon-dev file >/dev/null
    CGO_ENABLED=1 /usr/local/go/bin/go build -trimpath \
      -ldflags '-s -w -X main.version=$VERSION' \
      -o bin/taxi-central-gui ./cmd/taxi-central-gui
  "
podman run --rm -v "$ROOT":/src:Z "$IMAGE" \
  chown -R "$(id -u):$(id -g)" /src/bin/taxi-central-gui

echo "GUI compilada: $OUT"
