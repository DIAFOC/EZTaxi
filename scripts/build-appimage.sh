#!/usr/bin/env bash
# Construye una AppImage del cliente de consola. La AppImage NO incluye
# MariaDB: requiere una base preparada y una configuración local.
# La entrega todo-en-uno recomendada es la imagen OCI.
set -Eeuo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
DIST="$ROOT/dist"
APPID="taxi-central"
APPDIR="$ROOT/build/appimage/TaxiCentral.AppDir"
TOOLS="$ROOT/build/tools"
TOOL="$TOOLS/appimagetool-x86_64.AppImage"
VERSION="${VERSION:-1.1.0}"

mkdir -p "$DIST" "$APPDIR/usr/bin" "$APPDIR/usr/share/applications" \
  "$APPDIR/usr/share/icons/hicolor/scalable/apps" "$TOOLS"

echo "Compilando binario estático…"
cd "$ROOT"
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -X main.version=$VERSION" \
  -o "$APPDIR/usr/bin/taxi-central" ./cmd/taxi-central

cp "$ROOT/deploy/appimage/AppRun" "$APPDIR/AppRun"
cp "$ROOT/deploy/appimage/taxi-central.desktop" "$APPDIR/$APPID.desktop"
cp "$ROOT/deploy/appimage/taxi-central.desktop" "$APPDIR/usr/share/applications/$APPID.desktop"
cp "$ROOT/deploy/appimage/taxi-central.svg" "$APPDIR/$APPID.svg"
cp "$ROOT/deploy/appimage/taxi-central.svg" "$APPDIR/usr/share/icons/hicolor/scalable/apps/$APPID.svg"
chmod +x "$APPDIR/AppRun"

if [[ ! -x "$TOOL" ]]; then
  echo "Descargando appimagetool…"
  if ! curl -fsSL -o "$TOOL" \
    "https://github.com/AppImage/appimagetool/releases/download/continuous/appimagetool-x86_64.AppImage"; then
    echo "No se pudo descargar appimagetool. La imagen OCI no requiere esta herramienta." >&2
    exit 1
  fi
  chmod +x "$TOOL"
fi

OUT="$DIST/TaxiCentral-$VERSION-x86_64.AppImage"
echo "Empaquetando $OUT…"
ARCH=x86_64 "$TOOL" --appimage-extract-and-run "$APPDIR" "$OUT"

echo
echo "AppImage creada: $OUT"
echo "Recuerde configurar TAXI_CONFIG o --config y disponer de MariaDB preparado."
echo "La entrega completa y portable es la imagen OCI (app + MariaDB)."
