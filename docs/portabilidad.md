# Pruebas de portabilidad y empaquetado

## 1. Binario estático

El programa se compila con `CGO_ENABLED=0`; el resultado es un ELF estático que
no depende de la glibc/musl del host ni de bibliotecas de MariaDB. La conexión se
hace por protocolo MySQL sobre TCP o socket Unix.

```bash
make build
file bin/taxi-central
# ELF 64-bit ... statically linked
```

## 2. Distrobox

Se usaron contenedores **distrobox** rootless sobre Fedora 44, con MariaDB 10.11
ejecutándose en otro contenedor y accesible por red local. En cada entorno se
ejecutaron:

- `taxi-central --version`
- `taxi-central --config <operador> --healthcheck`
- menú de solo consulta con informe general (RBAC de lectura)
- salida limpia

| Contenedor | Imagen | SO reportado | Resultado |
|---|---|---|---|
| `taxi-fedora` | `docker.io/library/fedora:44` | Fedora Linux 44 (Container Image) | 4/4 comprobaciones |
| `taxi-rocky9` | `quay.io/rockylinux/rockylinux:9` | Rocky Linux 9.9 (Blue Onyx) | 4/4 |
| `taxi-rhel9` | `registry.access.redhat.com/ubi9/ubi:latest` | Red Hat Enterprise Linux 9.9 (UBI) | 4/4 |
| `taxi-mint` | `docker.io/linuxmintd/mint22.2-amd64` | Ubuntu 24.04.5 LTS (base de Mint 22.2) | 4/4 |
| `taxi-opensuse` | `docker.io/opensuse/leap:15.6` | openSUSE Leap 15.6 | 4/4 |

**Total: 20 comprobaciones, 0 fallos.**
Resumen: [`evidencias/resumen-portabilidad.txt`](./evidencias/resumen-portabilidad.txt)
Evidencias por entorno: [`evidencias/portabilidad-taxi-fedora.txt`](./evidencias/portabilidad-taxi-fedora.txt),
[`rocky9`](./evidencias/portabilidad-taxi-rocky9.txt),
[`rhel9`](./evidencias/portabilidad-taxi-rhel9.txt),
[`mint`](./evidencias/portabilidad-taxi-mint.txt),
[`opensuse`](./evidencias/portabilidad-taxi-opensuse.txt).

### Crear los contenedores

```bash
distrobox create --name taxi-fedora   --image docker.io/library/fedora:44 --yes
distrobox create --name taxi-rocky9   --image quay.io/rockylinux/rockylinux:9 --yes
distrobox create --name taxi-rhel9    --image registry.access.redhat.com/ubi9/ubi:latest --yes
distrobox create --name taxi-mint     --image docker.io/linuxmintd/mint22.2-amd64 --yes
distrobox create --name taxi-opensuse --image docker.io/opensuse/leap:15.6 --yes
```

### Repetir las pruebas

```bash
make build
TAXI_CONFIG="$HOME/.config/taxi-central/config.env" \
TAXI_READ_CONFIG="$HOME/.config/taxi-central/consulta.env" \
  ./tests/distrobox-portabilidad.sh
```

Notas:

- RHEL se probó con la imagen pública **UBI 9**, compatible con RHEL 9; no se
  utilizó una suscripción de RHEL.
- La imagen de Linux Mint reporta internamente Ubuntu 24.04, que es su base.
- Las pruebas validan el binario en el espacio de usuario de cada distribución;
  no instalan MariaDB dentro de cada distrobox. Para la entrega todo-en-uno se usa
  la imagen OCI, que ya incluye MariaDB.
- El scope solicitado era RHEL, Fedora, Rocky Linux, Linux Mint y openSUSE; los
  cinco están cubiertos.

## 3. Imagen OCI

La imagen `localhost/taxi-central:1.1.0` se construyó con Podman rootless
(`Containerfile`, stage de Go + `mariadb:10.11`) y se probó:

1. primera ejecución con volúmenes vacíos: inicializa MariaDB, aplica esquema,
   crea cuentas, carga datos de ejemplo y muestra el menú;
2. segunda ejecución con los mismos volúmenes: no reconstruye la base y muestra
   el resumen con los datos persistidos;
3. `--healthcheck`: responde `TAXI_CENTRAL_OK`.

```bash
./scripts/build-oci.sh
podman run --rm -it \
  -v taxi-mysql:/var/lib/mysql \
  -v taxi-config:/var/lib/taxi-central \
  localhost/taxi-central:1.1.0
```

Ver el análisis y la salida en [`empaquetado.md`](./empaquetado.md).

## 4. AppImage

Se construyó una AppImage del **cliente** (no incluye MariaDB) con
`scripts/build-appimage.sh` y se verificó en el host y en Fedora 44:

```bash
./dist/TaxiCentral-1.1.0-x86_64.AppImage --appimage-extract-and-run --version
./dist/TaxiCentral-1.1.0-x86_64.AppImage --appimage-extract-and-run \
  --config "$HOME/.config/taxi-central/config.env" --healthcheck
```

La AppImage requiere FUSE o el modo `--appimage-extract-and-run`; además necesita
una MariaDB preparada y un archivo de configuración local. Por eso no es la
entrega todo-en-uno. La justificación está en [`empaquetado.md`](./empaquetado.md).

## 5. Portabilidad de la GUI

Además del CLI estático, la GUI se compila en el host actual con `make gui-run`
(Fedora 44/45 incluido) y la AppImage se empaqueta con `make gui-appimage` con
bibliotecas OpenGL/X11/Wayland y drivers DRI de respaldo. La AppImage de
compatibilidad se construyó en Rocky Linux 9 como base de glibc antigua. Se verificó:

- `taxi-central-gui --version` y `--healthcheck` en el host Fedora 44;
- apertura del binario nativo en el escritorio sin errores de OpenGL ni de hilos;
- `TaxiCentralGUI-1.1.0-x86_64.AppImage --appimage-extract-and-run` en el host;
- la misma AppImage dentro de distrobox Fedora 44 y Linux Mint con display
  compartido, sin errores de bibliotecas faltantes.

La GUI requiere display y OpenGL; para entornos sin display se conserva el CLI y
la imagen OCI. Capturas reales del renderizado headless: [`gui.md`](./gui.md).
