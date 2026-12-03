#!/usr/bin/env bash
# Construye la AppImage de la GUI nativa.
# Requiere: bin/taxi-central-gui compilado, linuxdeploy y appimagetool.
# BUILD_CONTAINER=<contenedor> usa las bibliotecas de ese contenedor (opcional;
# útil para generar una AppImage de compatibilidad con glibc antigua).
set -Eeuo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
VERSION="${VERSION:-1.1.0}"
GUI_BIN="${GUI_BIN:-$ROOT/bin/taxi-central-gui}"
CLI_BIN="${CLI_BIN:-$ROOT/bin/taxi-central}"
APPDIR="$ROOT/build/appimage-gui/TaxiCentralGUI.AppDir"
OUT="$ROOT/dist/TaxiCentralGUI-$VERSION-x86_64.AppImage"
TOOLS="$ROOT/build/tools"
LINUXDEPLOY="$TOOLS/linuxdeploy-x86_64.AppImage"
APPIMAGETOOL="$TOOLS/appimagetool-x86_64.AppImage"
BUILD_CONTAINER="${BUILD_CONTAINER:-}"
LIBDIR="${LIBDIR:-}"
if [[ -z "$LIBDIR" ]]; then
  if [[ -d /usr/lib64 ]]; then
    LIBDIR=/usr/lib64
  elif [[ -d /usr/lib/x86_64-linux-gnu ]]; then
    LIBDIR=/usr/lib/x86_64-linux-gnu
  else
    echo "No se encontró el directorio de bibliotecas nativas (/usr/lib64 o /usr/lib/x86_64-linux-gnu)." >&2
    exit 2
  fi
fi

if [[ ! -x "$GUI_BIN" ]]; then
  echo "No existe $GUI_BIN. Compile primero (make gui-build o make gui-run)." >&2
  exit 2
fi
if [[ -n "$BUILD_CONTAINER" && -d "$APPDIR" ]]; then
  podman exec --user root "$BUILD_CONTAINER" sh -lc "chown -R $(id -u):$(id -g) '$APPDIR' 2>/dev/null || true"
fi
rm -rf "$APPDIR"
mkdir -p "$TOOLS" "$ROOT/dist" "$APPDIR/usr/bin" "$APPDIR/usr/share/applications" \
  "$APPDIR/usr/share/icons/hicolor/scalable/apps"

if [[ ! -x "$LINUXDEPLOY" ]]; then
  curl -fsSL -o "$LINUXDEPLOY" \
    "https://github.com/linuxdeploy/linuxdeploy/releases/download/continuous/linuxdeploy-x86_64.AppImage"
  chmod +x "$LINUXDEPLOY"
fi
if [[ ! -x "$APPIMAGETOOL" ]]; then
  curl -fsSL -o "$APPIMAGETOOL" \
    "https://github.com/AppImage/appimagetool/releases/download/continuous/appimagetool-x86_64.AppImage"
  chmod +x "$APPIMAGETOOL"
fi

cp "$GUI_BIN" "$APPDIR/usr/bin/taxi-central-gui"
cp "$CLI_BIN" "$APPDIR/usr/bin/taxi-central"
cp "$ROOT/deploy/appimage/taxi-central-gui.desktop" "$APPDIR/taxi-central-gui.desktop"
cp "$ROOT/deploy/appimage/taxi-central-gui.desktop" "$APPDIR/usr/share/applications/taxi-central-gui.desktop"
cp "$ROOT/deploy/appimage/taxi-central.svg" "$APPDIR/taxi-central-gui.svg"
cp "$ROOT/deploy/appimage/taxi-central.svg" "$APPDIR/usr/share/icons/hicolor/scalable/apps/taxi-central-gui.svg"
cp "$ROOT/deploy/appimage/AppRunGUI" "$APPDIR/AppRun"
chmod +x "$APPDIR/AppRun"

GALLIUM="$(ls "$LIBDIR"/libgallium-*.so 2>/dev/null | head -1 || true)"
LLVM="$(ls "$LIBDIR"/libLLVM.so.* 2>/dev/null | head -1 || true)"
if [[ -n "$BUILD_CONTAINER" ]]; then
  GALLIUM="$(podman exec "$BUILD_CONTAINER" sh -lc 'ls /usr/lib64/libgallium-*.so | head -1')"
  LLVM="$(podman exec "$BUILD_CONTAINER" sh -lc 'ls /usr/lib64/libLLVM.so.* | head -1')"
fi
if [[ -z "$GALLIUM" || -z "$LLVM" ]]; then
  echo "No se encontraron libgallium/libLLVM; instale Mesa para empaquetar la GUI." >&2
  exit 2
fi

libs=(
  "$LIBDIR/libwayland-client.so.0"
  "$LIBDIR/libGL.so.1"
  "$LIBDIR/libX11.so.6"
  "$LIBDIR/libGLX.so.0"
  "$LIBDIR/libGLdispatch.so.0"
  "$LIBDIR/libxcb.so.1"
  "$LIBDIR/libGLX_mesa.so.0"
  "$LIBDIR/libEGL_mesa.so.0"
  "$GALLIUM"
  "$LLVM"
  "$LIBDIR/libSPIRV-Tools.so"
  "$LIBDIR/libzstd.so.1"
  "$LIBDIR/libdrm.so.2"
  "$LIBDIR/libxcb-glx.so.0"
  "$LIBDIR/libX11-xcb.so.1"
  "$LIBDIR/libxcb-shm.so.0"
  "$LIBDIR/libxcb-dri3.so.0"
  "$LIBDIR/libxcb-present.so.0"
  "$LIBDIR/libxcb-xfixes.so.0"
  "$LIBDIR/libxcb-randr.so.0"
  "$LIBDIR/libxcb-sync.so.1"
  "$LIBDIR/libxshmfence.so.1"
  "$LIBDIR/libexpat.so.1"
)
args=(--appdir "$APPDIR" --executable "$APPDIR/usr/bin/taxi-central-gui" --output appimage)
for lib in "${libs[@]}"; do
  args+=(--library "$lib")
done

if [[ -n "$BUILD_CONTAINER" ]]; then
  podman exec --user "$(id -u):$(id -g)" "$BUILD_CONTAINER" sh -lc "cd '$ROOT' && '$LINUXDEPLOY' --appimage-extract-and-run ${args[*]}"
  podman exec --user "$(id -u):$(id -g)" "$BUILD_CONTAINER" sh -lc "mkdir -p '$APPDIR/usr/lib/dri' && cp /usr/lib64/dri/swrast_dri.so /usr/lib64/dri/zink_dri.so /usr/lib64/dri/kms_swrast_dri.so '$APPDIR/usr/lib/dri/'"
else
  "$LINUXDEPLOY" --appimage-extract-and-run "${args[@]}"
  mkdir -p "$APPDIR/usr/lib/dri"
  cp "$LIBDIR"/dri/swrast_dri.so "$LIBDIR"/dri/zink_dri.so "$LIBDIR"/dri/kms_swrast_dri.so "$APPDIR/usr/lib/dri/"
fi

# linuxdeploy crea una AppImage intermedia; reemplazamos AppRun y empaquetamos
# de nuevo para fijar LIBGL_DRIVERS_PATH y ofrecer --cli.
rm -f "$ROOT/Sitio_de_Taxis_Central_—_GUI-x86_64.AppImage"
"$APPIMAGETOOL" --appimage-extract-and-run "$APPDIR" "$OUT"

echo
echo "AppImage GUI creada: $OUT"
echo "Incluye bibliotecas OpenGL/X11/Wayland y drivers DRI de respaldo."
