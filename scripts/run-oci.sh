#!/usr/bin/env bash
# Ejecuta la imagen OCI todo-en-uno con volúmenes persistentes.
set -Eeuo pipefail
IMAGE="${IMAGE:-localhost/taxi-central:1.1.0}"
exec podman run --rm -it \
  -v taxi-mysql:/var/lib/mysql \
  -v taxi-config:/var/lib/taxi-central \
  "$IMAGE" "$@"
