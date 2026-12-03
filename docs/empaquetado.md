# Análisis de viabilidad y empaquetado

## 1. Restricciones que condicionaron la elección

El proyecto académico exige, además de la aplicación:

- un usuario de base de datos exclusivo de la aplicación y con privilegios mínimos,
- vistas, procedimientos almacenados, funciones almacenadas y triggers,
- separación entre la cuenta de preparación y la cuenta de operación,
- una base relacional con integridad referencial y transacciones.

**SQLite** es excelente para incrustarse, pero no ofrece de forma estándar
procedimientos/funciones almacenadas ni cuentas de base de datos separadas con
grants. Usarlo obligaría a mover esas reglas a la aplicación y a incumplir los
requisitos 6.1, 6.3 y 6.4 del documento. Por eso se eligió **MariaDB 10.11**
(compatible con MySQL), que sí permite demostrar todos los objetos y un RBAC real
con dos cuentas de aplicación.

## 2. Lenguaje

Se evaluaron Perl, Java y Go:

| Opción | Ventaja | Inconveniente para este proyecto |
|---|---|---|
| **Go (elegido)** | Compila a un binario estático único, sin runtime; arranque rápido; `database/sql` parametrizado; excelente para OCI/AppImage. | Menos “clásico” que Java para un curso, pero cumple y simplifica el despliegue. |
| Java | Multiplataforma y muchas bibliotecas. | Requiere JRE; para AppImage habría que embeber una JVM y el arranque/peso aumentan. GraalVM native añade complejidad. |
| Perl | Instalado en muchas distribuciones y fácil de editar. | Necesita intérprete y módulos DBI/DBD::MariaDB; empaquetado estático menos directo y pruebas más frágiles. |

Go permitió compilar el mismo binario para Fedora, Rocky, RHEL/UBI, Mint y
openSUSE y ejecutarlo sin instalar Go ni bibliotecas adicionales. Las pruebas de
distrobox confirman el resultado.

## 3. AppImage frente a OCI

### 3.1 AppImage del cliente (viable y construida)

Se generó `dist/TaxiCentral-1.1.0-x86_64.AppImage` con:

- binario estático `CGO_ENABLED=0`;
- `AppRun`, `.desktop` e icono;
- `appimagetool` (se descarga al construir, no se versiona);
- ~3.1 MB.

Se probó en el host y en un contenedor Fedora 44:

```bash
./dist/TaxiCentral-1.1.0-x86_64.AppImage --appimage-extract-and-run --version
./dist/TaxiCentral-1.1.0-x86_64.AppImage --appimage-extract-and-run \
  --config "$HOME/.config/taxi-central/config.env" --healthcheck
```

**Limitación:** una AppImage es un contenedor de usuario, no un servidor. No
incluye MariaDB. Embeber el servidor MariaDB dentro de la AppImage obligaría a
incluir el motor, inicializar un `datadir`, manejar usuarios/permisos, sockets,
señales, actualizaciones y persistencia de datos fuera de la AppImage. Además, la
AppImage se monta de solo lectura y tendría que escribir datos en otro directorio,
con riesgos de permisos y de FUSE. No es una entrega robusta para un sistema con
base de datos y usuarios separados.

### 3.2 Imagen OCI todo-en-uno (elegida)

La imagen `localhost/taxi-central:1.1.0` (368 MB) contiene:

- binarios Go estáticos;
- MariaDB 10.11;
- scripts SQL y `taxi-setup`;
- entrypoint que inicializa la base en el primer arranque y crea cuentas/secretos;
- volumen persistente para MySQL y otro para configuración.

Se construye con Podman rootless y también con Buildah:

```bash
./scripts/build-oci.sh
# o:
podman build -t localhost/taxi-central:1.1.0 -f Containerfile .
```

Ejecución:

```bash
podman run --rm -it \
  -v taxi-mysql:/var/lib/mysql \
  -v taxi-config:/var/lib/taxi-central \
  localhost/taxi-central:1.1.0
```

Ventajas:

- No requiere instalar MariaDB ni Go en el host.
- Funciona en las distribuciones del alcance mediante Podman rootless.
- Conserva datos en volúmenes y no reconstruye la base en reinicios.
- La aplicación usa `taxi_operador`; la cuenta administradora sólo se emplea en
  la preparación inicial y su contraseña se guarda en el volumen de secretos
  (`0600`), nunca en la imagen.
- El mismo artefacto se puede distribuir como tar de imagen o subir a un registro.

Contras:

- Requiere Podman/Buildah y un kernel Linux moderno.
- El contenedor contiene un proceso MariaDB y un proceso de aplicación; no es un
  servicio multiinquilino ni reemplaza respaldos/operación de producción.
- No es una imagen “distroless” estricta: MariaDB necesita su sistema base para
  correr el servidor. Sí se usan binarios estáticos de Go para la app.
- En un entorno real habría que externalizar la base, hacer respaldos y rotar
  credenciales.

## 4. Empaquetado de la GUI local

La GUI nativa (`taxi-central-gui`) requiere OpenGL/X11 o Wayland. El binario local
se compila con `make gui-run` en el host actual (Fedora 44/45 incluido); si faltan
encabezados gráficos, el script usa un contenedor Go genérico de respaldo. La
AppImage se empaqueta con `make gui-appimage` como
`dist/TaxiCentralGUI-1.1.0-x86_64.AppImage` (~65 MB comprimidos), incluyendo:

- `libGL`, `libGLX`, `libGLdispatch`, `libX11`, `libwayland-*`, `libxkbcommon`;
- `libGLX_mesa`, `libEGL_mesa`, `libgallium`, `libLLVM` y sus dependencias;
- drivers DRI `swrast`, `zink` y `kms_swrast` para renderizado por software;
- el CLI `taxi-central` además de la GUI (`--cli`).

```bash
make gui-run      # compila en el host y abre la GUI
make gui-appimage # empaqueta un binario ya compilado
./dist/TaxiCentralGUI-1.1.0-x86_64.AppImage --appimage-extract-and-run \
  --config "$HOME/.config/taxi-central/config.env"
```

La AppImage fue probada en el host y en Fedora/Mint con display compartido. Para
uso local sin AppImage: `make gui-run` con las bibliotecas de desarrollo
instaladas. La GUI sigue necesitando una MariaDB externa; no se embebe el servidor.

## 5. Pruebas de empaquetado

- OCI: primera ejecución con volúmenes vacíos (inicializa y prepara), segunda
  ejecución (persistencia) y healthcheck. Ver
  [`evidencias/empaquetado.txt`](./evidencias/empaquetado.txt).
- Portabilidad del binario en cinco distrobox: ver
  [`portabilidad.md`](./portabilidad.md).
- AppImage: versión y healthcheck en host y Fedora 44; ver la misma evidencia de
  empaquetado.

## 6. Decisión final

| Uso | Artefacto |
|---|---|
| Demostración y entrega portable completa | **Imagen OCI** con app + MariaDB. |
| GUI local en escritorio Linux | **AppImage GUI** con OpenGL y drivers DRI incluidos. |
| Instalación existente con MariaDB central | Binario estático (`make build`) o AppImage del cliente. |
| Desarrollo/pruebas | MariaDB rootless + binarios locales + matrix script. |

La AppImage se entrega como opción de cliente, pero **no** se presenta como
sustituto de la entrega todo-en-uno. Elegir OCI no reduce el cumplimiento
académico: el esquema, los usuarios, las vistas, procedimientos, funciones,
triggers y pruebas son los mismos; sólo cambia el medio de distribución.
