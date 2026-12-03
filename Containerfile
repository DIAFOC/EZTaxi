# =====================================================================
# Imagen OCI todo-en-uno: aplicación Go + servidor MariaDB 10.11.
# La aplicación se conecta con una cuenta de privilegios mínimos; la
# cuenta administradora solo se usa durante la preparación inicial.
# =====================================================================

FROM docker.io/library/golang:1.26-alpine AS build
ARG VERSION=1.1.0
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -X main.version=${VERSION}" -o /out/taxi-central ./cmd/taxi-central \
 && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/taxi-setup ./cmd/taxi-setup \
 && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/taxi-privprobe ./cmd/taxi-privprobe

FROM docker.io/library/mariadb:10.11

LABEL org.opencontainers.image.title="Sitio de Taxis Central" \
      org.opencontainers.image.description="Sistema académico de despacho de taxis con MariaDB" \
      org.opencontainers.image.licenses="Uso académico" \
      org.opencontainers.image.version="1.1.0"

COPY --from=build /out/taxi-central /usr/local/bin/taxi-central
COPY --from=build /out/taxi-setup /usr/local/bin/taxi-setup
COPY --from=build /out/taxi-privprobe /usr/local/bin/taxi-privprobe
COPY db /opt/taxi/db
COPY deploy/container-entrypoint.sh /usr/local/bin/taxi-entrypoint
RUN chmod 0755 /usr/local/bin/taxi-entrypoint /usr/local/bin/taxi-central /usr/local/bin/taxi-setup /usr/local/bin/taxi-privprobe \
 && mkdir -p /var/lib/taxi-central && chmod 0700 /var/lib/taxi-central

ENV TAXI_CONFIG=/var/lib/taxi-central/config.env \
    TAXI_READ_CONFIG=/var/lib/taxi-central/consulta.env \
    TAXI_SECRETS_DIR=/var/lib/taxi-central \
    TAXI_SQL_DIR=/opt/taxi/db \
    TAXI_SEED=1

VOLUME ["/var/lib/mysql", "/var/lib/taxi-central"]
ENTRYPOINT ["/usr/local/bin/taxi-entrypoint"]
