# Sitio de Taxis Central — Sistema de despacho y cobros

Sistema académico de consola **y GUI local** para administrar clientes, conductores,
vehículos, solicitudes de viaje, asignaciones, tarifas y pagos de un sitio de
taxis. Está implementado en **Go** con **MariaDB 10.5+** y cumple los objetos
obligatorios de base de datos: usuarios con privilegios mínimos, vistas,
procedimientos, funciones y triggers.

> El cliente describió el problema sin términos técnicos. Este repositorio es la
> solución completa: esquema relacional, datos ficticios, programa CRUD de
> consola, informes, pruebas y empaquetado portable.
>
> Mapa de cumplimiento por requisito: [`docs/checklist-requerimientos.md`](docs/checklist-requerimientos.md).

---

## TL;DR — uso rápido

### GUI local (recomendada para la demo)

```bash
make gui-run
# o con una configuración concreta:
TAXI_CONFIG="$HOME/.config/taxi-central/config.env" make gui-run
```

`make gui-run` compila la GUI en el host actual y la abre de inmediato. Si faltan
encabezados gráficos, usa un contenedor Go genérico de respaldo; no depende de
Rocky ni de una distribución concreta. Probado en Fedora 44/45. La GUI necesita
una MariaDB preparada y un archivo de configuración local.

```bash
# AppImage opcional (cliente GUI con OpenGL/X11/Wayland):
make gui-appimage
./dist/TaxiCentralGUI-1.1.0-x86_64.AppImage --appimage-extract-and-run \
  --config "$HOME/.config/taxi-central/config.env"
```

### OCI todo-en-uno (CLI + MariaDB)

```bash
podman run --rm -it \
  -v taxi-mysql:/var/lib/mysql \
  -v taxi-config:/var/lib/taxi-central \
  ghcr.io/diafoc/eztaxi:latest
```

La imagen se publica como `ghcr.io/diafoc/eztaxi`; si hace fork, ajuste el
owner/repo. La primera ejecución crea la base, las cuentas limitadas y los datos
ficticios. Flujo de demostración:
**4 → 1** nueva solicitud, **4 → 4** asignar, **4 → 5** iniciar, **4 → 6**
completar, **5 → 2** cobrar y **6 → 5** ingresos.

---

## 1. Alcance

El sistema coordina la operación administrativa del sitio de taxis:

- Alta, consulta, modificación y retiro lógico de clientes, conductores y vehículos.
- Solicitudes inmediatas y programadas, con cliente registrado o contacto ocasional.
- Asignación de un conductor y un vehículo disponibles por viaje.
- Control de capacidad y de traslapes en una ventana estimada de **60 minutos**.
- Flujo de estados `SOLICITADO → ASIGNADO → EN_CURSO → COMPLETADO`,
  con cancelación controlada.
- Registro de un único pago por viaje completado, exactamente por la tarifa acordada.
- Informes de pendientes, en curso, pendientes de cobro, ingresos por día/periodo y
  desempeño por conductor.
- Retiro lógico que conserva historial; no se permite borrar físicamente clientes,
  conductores, vehículos, viajes ni pagos desde la aplicación.

Fuera de alcance: GPS, mapas, despacho automático, app móvil, rutas, pagos bancarios
o procesamiento real de tarjetas. **No se solicitan ni almacenan datos de tarjetas**;
solo se registra el método y el importe.

---

## 2. Decisiones técnicas

| Decisión | Elección | Motivo |
|---|---|---|
| Lenguaje | **Go 1.24+** | Un único binario estático, sin runtime externo; compila y se ejecuta en todas las distribuciones objetivo. Más simple de empaquetar que Java/Perl para este alcance. |
| Motor | **MariaDB 10.5+** | SQLite no permite cumplir de forma estándar los requisitos de procedimientos, funciones, triggers y **cuentas de base de datos con privilegios mínimos**. MariaDB sí. |
| Interfaz | **CLI de menús + GUI local Fyne** | El cliente acepta consola; Fyne añade un tablero de despacho nativo, con temas claro/oscuro y acento CDMX/NY, sin WebView/Electron. |
| Entrega portable recomendada | **Imagen OCI** con la app + MariaDB | Incluye el motor y evita instalaciones frágiles en el host. Se construye con `podman build`/Buildah y se ejecuta rootless. |
| Entrega opcional | **AppImage del cliente y de la GUI** | Binario estático para CLI; la GUI se empaqueta con bibliotecas OpenGL/X11/Wayland y drivers DRI. Una AppImage no debe embeber un servidor MariaDB de forma confiable. |
| RBAC | **Dos cuentas de aplicación** | `taxi_operador` (API de negocio) y `taxi_consulta` (solo lectura). La aplicación nunca usa `root`. |

El análisis de viabilidad de AppImage vs. OCI está en
[`docs/empaquetado.md`](docs/empaquetado.md).

---

## 3. Requisitos e instalación

### Opción A — Imagen OCI todo-en-uno (recomendada)

Requisitos: `podman` (o Buildah, rootless) en Linux.

```bash
./scripts/build-oci.sh
podman volume create taxi-mysql
podman volume create taxi-config
podman run --rm -it \
  -v taxi-mysql:/var/lib/mysql \
  -v taxi-config:/var/lib/taxi-central \
  localhost/taxi-central:1.1.0
```

O simplemente `make image && make oci-run`.

En la primera ejecución el contenedor:

1. inicializa MariaDB,
2. crea el esquema, los objetos y los datos ficticios,
3. genera contraseñas aleatorias de aplicación y configuración local con permisos `0600`,
4. abre el menú del programa.

Las contraseñas quedan dentro del volumen `taxi-config`, no en la imagen ni en el
repositorio. En ejecuciones posteriores no se reconstruye la base. Mantenga los
dos volúmenes juntos: si elimina sólo uno, elimine ambos para reinicializar de
forma consistente (los datos de la base se perderán).

También se puede verificar sólo la conexión:

```bash
podman run --rm \
  -v taxi-mysql:/var/lib/mysql -v taxi-config:/var/lib/taxi-central \
  localhost/taxi-central:1.1.0 --healthcheck
```

### Opción A2 — Imagen publicada en GitHub Container Registry (GHCR)

El workflow [`.github/workflows/oci.yml`](.github/workflows/oci.yml) construye y
publica la imagen en GHCR cuando se hace push a `main` o se crea un tag `v*`.

```bash
# Si el paquete es privado, autentíquese primero con un PAT con read:packages:
# echo "$CR_PAT" | podman login ghcr.io -u TU_USUARIO --password-stdin

podman pull ghcr.io/diafoc/eztaxi:latest
podman run --rm -it \
  -v taxi-mysql:/var/lib/mysql \
  -v taxi-config:/var/lib/taxi-central \
  ghcr.io/diafoc/eztaxi:latest
```

La imagen se publica como `ghcr.io/diafoc/eztaxi` (GHCR usa minúsculas). El workflow
publica `latest` desde `main`, tags por rama, SHA y versiones semánticas cuando
se empuja un tag como `v1.1.0`, y crea un **GitHub Release** para ese tag. Si el
paquete debe ser público, cambie su visibilidad en **GitHub → Packages → Package
settings**.

Verificación sin abrir el menú:

```bash
podman run --rm \
  -v taxi-mysql:/var/lib/mysql \
  -v taxi-config:/var/lib/taxi-central \
  ghcr.io/diafoc/eztaxi:latest --healthcheck
```

Actualizar la imagen conserva los volúmenes:

```bash
podman pull ghcr.io/diafoc/eztaxi:latest
# detenga el contenedor anterior y vuelva a ejecutar el comando de podman run
```

### Opción B — Binario + MariaDB local

Requisitos: Go 1.24+, un servidor MariaDB 10.5+ (10.11 probado) y un usuario
administrador de preparación. La opción OCI evita instalar todo esto en el host.
Paquetes típicos (no se probaron instalaciones nativas, sólo el binario en cada
distro):

- Fedora / Rocky / RHEL: `sudo dnf install golang mariadb-server`
  (en RHEL/Rocky puede requerir habilitar el módulo MariaDB del repositorio).
- Linux Mint: `sudo apt install golang mariadb-server`.
- openSUSE: `sudo zypper install go mariadb mariadb-server`.

```bash
make build
# Inicie MariaDB y ejecute la preparación como cuenta administradora.
# La contraseña se pasa por entorno; no se guarda en el repositorio.
TAXI_DB_ADMIN_PASSWORD='<contraseña-administradora-local>' \
  ./bin/taxi-setup --host 127.0.0.1 --port 3306 --reset \
  --config-out "$HOME/.config/taxi-central/config.env" \
  --config-readout "$HOME/.config/taxi-central/consulta.env"

./bin/taxi-central --config "$HOME/.config/taxi-central/config.env"
```

Si prefiere una MariaDB desechable en contenedor:

```bash
./scripts/dev-db-podman.sh start
# El script indica la ruta del archivo administrador generado (0600) y el comando
# exacto de taxi-setup; no imprime contraseñas.
```

`taxi-setup` es una herramienta **de preparación**. Se conecta como administrador
sólo durante el despliegue y escribe la configuración local. La aplicación
`taxi-central` **nunca** se conecta como administrador: usa `taxi_operador` o
`taxi_consulta`.

#### Variables de configuración

`taxi-central` puede leer un archivo `KEY=VALUE` (por defecto
`~/.config/taxi-central/config.env`, o `--config`/`TAXI_CONFIG`) o variables de
entorno:

| Variable | Uso |
|---|---|
| `TAXI_DB_HOST`, `TAXI_DB_PORT` | Servidor MariaDB. |
| `TAXI_DB_SOCKET` | Alternativa de socket Unix; ignora host/puerto. |
| `TAXI_DB_NAME` | Nombre de base; el esquema entregado usa `taxi_central`. |
| `TAXI_DB_USER`, `TAXI_DB_PASSWORD` | Cuenta de aplicación. |
| `TAXI_DB_PASSWORD_FILE` | Alternativa local para no poner la contraseña en el entorno. |
| `TAXI_APP_ROLE` | `operador` o `consulta` (RBAC de interfaz). |

Los archivos generados se escriben con permisos `0600`. Ejemplo de estructura
(sin contraseñas reales):

```dotenv
TAXI_DB_HOST=127.0.0.1
TAXI_DB_PORT=3306
TAXI_DB_NAME=taxi_central
TAXI_DB_USER=taxi_operador
TAXI_DB_PASSWORD=<generada-por-taxi-setup>
TAXI_APP_ROLE=operador
```

Los archivos de configuración **no se versionan** (ver `.gitignore`). Para la
entrega escolar no se incluyen contraseñas en el repositorio; se generan en el
entorno de ejecución y se entregan por un canal local seguro.

---

## 4. Uso del programa

### GUI local (Fyne)

La GUI nativa `taxi-central-gui` ofrece un tablero de despacho con tarjetas por
viaje, acciones por estado, formularios CRUD, pagos, informes, búsqueda local y
una barra de ETA visual para la llegada/progreso estimado (no es GPS).

![GUI de despacho](docs/evidencias/despacho.png)

```bash
make gui-run
# o sólo compilar:
make gui-build
# AppImage con bibliotecas OpenGL incluidas:
make gui-appimage
./dist/TaxiCentralGUI-1.1.0-x86_64.AppImage --appimage-extract-and-run \
  --config "$HOME/.config/taxi-central/config.env"
```

Incluye tema claro/oscuro, acento CDMX (rosa mexicano) o Nueva York (amarillo con
dominó), preferencias persistentes y actualización automática. Documentación y
capturas: [`docs/gui.md`](docs/gui.md).

### CLI de consola

Al iniciar se muestra el menú principal:

```
1) Clientes
2) Conductores
3) Vehículos
4) Viajes y asignaciones
5) Pagos
6) Consultas e informes
7) Tarifas
0) Salir
```

### Flujo de demostración solicitado

1. **Clientes → Registrar cliente**: capture nombre y teléfono (7–15 dígitos);
   también puede usar el cliente ocasional en el paso 3.
2. **Viajes y asignaciones → Registrar solicitud de viaje**: elija cliente u
   ocasional, origen, destino, pasajeros, modalidad inmediata/programada, tarifa
   de referencia e importe acordado.
3. **Viajes y asignaciones → Asignar conductor y vehículo**: el sistema muestra
   viajes pendientes y recursos disponibles; rechaza capacidad insuficiente,
   indisponibilidad o traslape de 60 minutos.
4. **Iniciar viaje** y luego **Completar viaje**. Al iniciar, un trigger marca al
   conductor y al vehículo como no disponibles; al completar o cancelar, los libera.
5. **Pagos → Registrar pago**: el importe debe ser exactamente la tarifa. Se
   registra un solo pago; el trigger marca el viaje como `pagado`.
6. **Consultas e informes → Ingresos por intervalo** y **Desempeño por conductor**.

La cuenta `taxi_consulta` puede iniciar el programa en modo lectura: ve listados,
historiales e informes, pero las opciones de escritura se ocultan y las grants de
base de datos también las deniegan.

### Menús de consulta

Los informes se calculan con vistas y funciones almacenadas:

- `vw_viajes_detalle`: detalle legible de viajes y pagos.
- `vw_viajes_pendientes_asignacion`, `vw_viajes_en_curso`,
  `vw_viajes_pendientes_cobro`.
- `vw_disponibilidad_conductores`, `vw_disponibilidad_vehiculos`.
- `vw_ingresos_por_dia` y `fn_ingresos_periodo`.
- `vw_viajes_conductores` + `fn_viajes_completados_conductor` y
  `fn_ingresos_conductor_periodo`.

---

## 5. Reglas y supuestos

Los detalles completos están en [`docs/supuestos.md`](docs/supuestos.md). En resumen:

- **Duración estimada:** 60 minutos desde `fecha_hora_solicitada`. El traslape se
  evalúa con intervalos `[inicio, inicio+60)`. Se consideran sólo viajes
  `ASIGNADO` y `EN_CURSO`; cancelados y completados liberan la ventana.
- **Disponibilidad:** bandera administrativa `disponible`. La asignación comprueba
  disponibilidad y traslapes, pero no apaga la bandera: un recurso puede aceptar
  otros viajes en ventanas no traslapadas. Al **iniciar** un viaje un trigger la
  apaga; al **completar/cancelar** la restaura. Las vistas muestran
  `viajes_activos`, `proximo_viaje` y `estado_operativo` para reflejar la ocupación.
- **Retiro lógico:** clientes, conductores y vehículos se marcan `activo=0` con
  motivo. No se aceptan nuevas asignaciones/uso, pero el historial permanece.
- **Placas:** se normalizan a mayúsculas alfanuméricas de 5–8 caracteres,
  inspiradas en el control vehicular de la CDMX (ej. `ABC1234`). Sólo una placa
  activa puede existir; al retirar el vehículo se libera.
- **Teléfonos:** se guardan sólo dígitos, 7–15; el app normaliza la captura.
- **Tarifas:** el importe se copia en `viajes.tarifa_acordada`. Cambiar la tarifa
  de referencia no modifica viajes históricos.
- **Pagos:** sólo un viaje `COMPLETADO`; un pago único, importe exacto, métodos
  `EFECTIVO`, `TARJETA` o `TRANSFERENCIA`, sin datos de tarjeta.
- **Programado:** fecha/hora futura. **Inmediato:** se registra con la hora actual
  (se toleran hasta 15 minutos de atraso en la solicitud).
- Moneda MXN, dos decimales; marcas de tiempo del servidor MariaDB.

---

## 6. Base de datos

Archivos en [`db/`](db/):

| Archivo | Contenido |
|---|---|
| `01_schema.sql` | Base, tablas, claves, restricciones e índices. |
| `02_functions.sql` | Funciones almacenadas obligatorias y auxiliares. |
| `03_views.sql` | Vistas de detalle, disponibilidad e informes. |
| `04_procedures.sql` | Procedimientos de alta, modificación, asignación, estados y pagos. |
| `05_triggers.sql` | Validaciones, disponibilidad automática, pago y protección de historial. |
| `06_seed.sql` | Datos ficticios de demostración y prueba. |
| `07_app_users.sql.template` | Plantilla de cuentas y grants mínimos; `taxi-setup` sustituye secretos. |

### Objetos obligatorios

- **Vistas usadas por el programa:** 13 vistas (detalle de viajes, disponibilidad,
  ingresos, pagos, historiales y reportes).
- **Procedimientos usados por el programa:** clientes, conductores, vehículos,
  tarifas, solicitudes, asignación de recursos, transición de estados y pago.
- **Funciones:** `fn_total_cobrado_viaje`, `fn_ingresos_periodo`,
  `fn_viajes_completados_conductor`, `fn_ingresos_conductor_periodo`, más
  normalizadores de teléfono/placa.
- **Triggers documentados:**
  - `trg_pagos_before_insert`: valida viaje completado, pago único e importe exacto.
  - `trg_pagos_after_insert`: marca `viajes.pagado = 1`.
  - `trg_viajes_before_insert` / `trg_viajes_before_update`: estados, recursos,
    tarifa, inmutabilidad después de asignar y coherencia de fechas.
  - `trg_viajes_after_update`: ocupa/libera disponibilidad al iniciar/terminar/cancelar.
  - Triggers `*_before_delete` en clientes, conductores, vehículos, viajes y pagos:
    impiden borrar historial desde la aplicación.
- **Separación de cuentas:** la creación/DDL se hace con `taxi-setup` y una cuenta
  administradora; la operación cotidiana usa `taxi_operador` o `taxi_consulta`.

### Privilegios mínimos

`taxi_operador` recibe únicamente:

- `SELECT` sobre las 13 vistas.
- `EXECUTE` sobre los procedimientos de negocio y funciones de informe.

No tiene `SELECT/INSERT/UPDATE/DELETE` sobre tablas base, ni acceso a `mysql.*`,
ni privilegios administrativos. `taxi_consulta` sólo tiene `SELECT` sobre vistas y
`EXECUTE` sobre las funciones de informe; no puede ejecutar procedimientos de
escritura. Prueba P02 lo demuestra; ver [`docs/evidencias/P02.txt`](docs/evidencias/P02.txt).

El diagrama E-R está en [`docs/diagrama-er.md`](docs/diagrama-er.md). La descripción
completa de vistas, procedimientos, funciones y triggers (evento, acción y prueba)
está en [`docs/objetos-bd.md`](docs/objetos-bd.md).

---

## 7. Pruebas y evidencias

### Pruebas unitarias / de compilación

```bash
go test -tags ci ./...
go test -tags ci ./internal/gui
make build
make gui-run
```

El tag `ci` usa el driver de pruebas de Fyne y permite ejecutar las pruebas sin
encabezados X11/OpenGL instalados. Para compilar la GUI de escritorio use
`make gui-run` o `make gui-build`, que sí requiere esas bibliotecas.

Evidencia de la ejecución de pruebas unitarias:
[`docs/evidencias/pruebas-unitarias.txt`](docs/evidencias/pruebas-unitarias.txt).
Pruebas de GUI/headless y capturas: [`docs/evidencias/pruebas-gui.txt`](docs/evidencias/pruebas-gui.txt).

### Matriz obligatoria P01–P23

Prerrequisito: base recién preparada con datos de ejemplo y dos configuraciones
(operador y consulta).

```bash
TAXI_DB_ADMIN_PASSWORD='<contraseña-admin>' ./bin/taxi-setup --host 127.0.0.1 \
  --port 13306 --reset \
  --config-out "$HOME/.config/taxi-central/config.env" \
  --config-readout "$HOME/.config/taxi-central/consulta.env"

TAXI_CONFIG="$HOME/.config/taxi-central/config.env" \
TAXI_READ_CONFIG="$HOME/.config/taxi-central/consulta.env" \
  ./tests/matriz-pruebas.sh
```

Resultado de la ejecución incluida en este repositorio:

- **93 comprobaciones, 0 fallos.**
- Evidencias completas: [`docs/evidencias/`](docs/evidencias/).
- Matriz con resultados y análisis: [`docs/matriz-pruebas.md`](docs/matriz-pruebas.md).

También existe un flujo local automatizado con MariaDB en contenedor:

```bash
./tests/run-local.sh
```

Además, `tests/crud-extra.sh` verifica las actualizaciones de cliente, conductor,
vehículo y solicitud, el retiro/reactivación de un cliente, el cambio de
disponibilidad y la conservación de la tarifa histórica: **12 comprobaciones, 0
fallos**. Evidencia: [`docs/evidencias/crud-extra.txt`](docs/evidencias/crud-extra.txt).

### Portabilidad

Se ejecutó el binario estático en contenedores **distrobox** de Fedora 44,
Rocky Linux 9.9, RHEL 9.9 (imagen UBI pública), Linux Mint 22.2 (base Ubuntu 24.04)
y openSUSE Leap 15.6:

- **20 comprobaciones, 0 fallos** (healthcheck MariaDB, RBAC de consulta, menú e informes).
- Detalles y evidencias: [`docs/portabilidad.md`](docs/portabilidad.md) y
  [`docs/evidencias/resumen-portabilidad.txt`](docs/evidencias/resumen-portabilidad.txt).

### Empaquetado OCI y AppImage

- La imagen OCI `localhost/taxi-central:1.1.0` se construyó y probó con Podman
  rootless. Incluye MariaDB, esquema y app; la primera ejecución prepara todo.
  Evidencia: [`docs/evidencias/empaquetado.txt`](docs/evidencias/empaquetado.txt).
- La AppImage opcional `dist/TaxiCentral-1.1.0-x86_64.AppImage` se construyó con
  `appimagetool` y se probó en el host y en Fedora 44. Es sólo el cliente: requiere
  MariaDB preparado y configuración. Ver [`docs/empaquetado.md`](docs/empaquetado.md).
- La AppImage de la GUI `dist/TaxiCentralGUI-1.1.0-x86_64.AppImage` se construyó
  con bibliotecas OpenGL/X11/Wayland y drivers DRI de respaldo, y se probó en el
  host, Fedora y Mint con display compartido. Ver [`docs/gui.md`](docs/gui.md).

---

## 8. Estructura del repositorio

```
.
├── cmd/
│   ├── taxi-central/      # programa de menús CLI
│   ├── taxi-central-gui/  # GUI local Fyne de despacho
│   ├── taxi-setup/        # preparación de base, cuentas y configuración
│   └── taxi-privprobe/    # verificación de privilegios para P02
├── internal/              # configuración, acceso a datos, validación, CLI y GUI
├── db/                    # DDL, vistas, procedures, funciones, triggers, seed
├── docs/                  # supuestos, E-R, GUI, matriz, portabilidad, empaquetado
│   └── evidencias/        # salidas reales de pruebas (sin secretos)
├── deploy/                # entrypoint OCI y artefactos AppImage
├── scripts/               # build OCI/AppImage, MariaDB local, GUI genérica
├── tests/                 # matriz P01–P23, distrobox, flujo local
├── .github/workflows/     # build y publicación de la imagen OCI en GHCR
├── Containerfile          # imagen OCI todo-en-uno
├── Makefile
├── go.mod / go.sum
└── README.md
```

---

## 9. Seguridad y datos

- Consultas SQL **parametrizadas**; no se concatenan valores de usuario.
- Validación en la interfaz y de nuevo en procedimientos/restricciones.
- Historial protegido con FK `RESTRICT`, retiro lógico y triggers que impiden DELETE.
- Sin credenciales en el repositorio: `taxi-setup` genera contraseñas aleatorias y
  escribe archivos `0600`; la configuración real está fuera del control de versiones.
- La cuenta administradora sólo se usa en preparación; la aplicación usa cuentas
  limitadas. La AppImage nunca incluye una contraseña.
- Para restringir el host de las cuentas de aplicación, use
  `taxi-setup --app-host localhost` (o el host concreto) en lugar del valor de
  desarrollo `%`; en MariaDB local puede usar socket Unix.
- Datos de ejemplo **ficticios**, sin información personal real.
- No se almacenan datos de tarjetas.

---

## 10. Limitaciones y notas

- El menú CLI se conserva por compatibilidad y para ejecutarse sin display; la GUI
  requiere un entorno gráfico con OpenGL (o los drivers de respaldo incluidos en
  la AppImage).
- La base no está diseñada para múltiples sucursales; representa un solo sitio.
- La duración de 60 min es una regla fija del proyecto, no una estimación por ruta.
- Las pruebas de distribución se hicieron en distrobox; no sustituyen una
  certificación formal de cada sistema operativo.
- No se entregó soporte para Windows; el alcance probado es Linux (RHEL/UBI,
  Fedora, Rocky, Mint y openSUSE). El binario Go podría compilarse para Windows,
  pero MariaDB y los scripts de preparación tendrían que adaptarse.
- Para producción real habría que añadir respaldo, rotación de credenciales,
  auditoría de accesos y una política de retención de datos.
