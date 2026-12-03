#!/usr/bin/env bash
# Construye la imagen OCI todo-en-uno con podman o buildah.
set -Eeuo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
VERSION="${VERSION:-1.1.0}"
TAG="${TAG:-localhost/taxi-central:$VERSION}"

cd "$ROOT"
if command -v podman >/dev/null 2>&1; then
  podman build --tag "$TAG" --file Containerfile .
elif command -v buildah >/dev/null 2>&1; then
  buildah bud --tag "$TAG" --file Containerfile .
else
  echo "Se requiere podman o buildah." >&2
  exit 1
fi

echo
echo "Imagen construida: $TAG"
echo "Ejecute:"
echo "  podman run --rm -it -v taxi-mysql:/var/lib/mysql -v taxi-config:/var/lib/taxi-central $TAG"
