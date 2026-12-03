# GUI local de despacho

La aplicación de escritorio se llama `taxi-central-gui` y está implementada con
**Fyne**, un toolkit GUI nativo en Go. Es una aplicación local, no una interfaz web:
no usa Electron, WebView, navegador ni servidor HTTP.

![Tablero de despacho](evidencias/despacho.png)

## Decisiones de diseño

| Alternativa | Evaluación |
|---|---|
| **Fyne (elegida)** | Comparte el lenguaje Go y la capa `store` del CLI, widgets reactivos, listas virtualizadas, temas claro/oscuro y empaquetado AppImage con bibliotecas nativas. |
| Tkinter/Tk | Buen encaje para una GUI local, pero exige Python + Tcl/Tk y una capa adicional para MariaDB; empaquetar intérprete y Tk por distribución complica más la entrega. |
| Electron/Tauri/Wails | Facilita una interfaz con HTML/CSS, pero introduce WebView/Chromium y más peso, justo lo que se quería evitar al pedir una GUI local. |
| GTK/Qt | Potentes, pero exigen más código CGO/dependencias y una curva de empaquetado mayor para este alcance. |

Fyne permite mantener una sola base de código para CLI y GUI y actualizar el
estado de la interfaz sin refrescos manuales constantes.

## Flujo principal

- **Despacho:** columnas `SOLICITADO`, `ASIGNADO`, `EN_CURSO` y `PENDIENTE DE COBRO`,
  con tarjetas por viaje, búsqueda local y métricas del día.
- **Tarjetas:** cliente/contacto, origen→destino, conductor, placa, tarifa,
  pasajeros, estado y acciones permitidas (`Asignar`, `Iniciar`, `Completar`,
  `Cancelar`, `Cobrar`, `Detalle`).
- **ETA visual:** barra de llegada/progreso por viaje. Es una **estimación visual**
  basada en la ventana de 60 minutos y en el estado actual; no es GPS ni telemetría.
- **Gestión:** formularios para clientes, conductores, vehículos y tarifas;
  disponibilidad, retiro/reactivación e historiales.
- **Pagos e informes:** cobro único, historial de pagos, ingresos por periodo y
  desempeño por conductor usando las mismas vistas/funciones del CLI.
- **Preferencias:** tema claro/oscuro, acento CDMX o Nueva York y actualización
  automática cada 15 segundos. Se guardan localmente con Fyne Preferences.

## Identidad visual

- **CDMX:** fondo claro/oscuro con rosa mexicano.
- **Nueva York:** acento amarillo y patrón dominó en la cabecera.
- **Modo oscuro:** disponible desde la cabecera y desde Ajustes.

![Tema oscuro](evidencias/despacho-oscuro.png)
![Acento Nueva York](evidencias/despacho-ny.png)

## Ejecutar

Con la base y la configuración existentes:

```bash
make gui-run
# o sólo compilar:
make gui-build
./bin/taxi-central-gui --config "$HOME/.config/taxi-central/config.env"
# Solo verificación de conexión, sin abrir ventana:
./bin/taxi-central-gui --config "$HOME/.config/taxi-central/config.env" --healthcheck
```

La GUI usa el mismo archivo de configuración y las mismas cuentas limitadas del
CLI. No hay credenciales nuevas ni un modo administrador.

## Empaquetar AppImage

`make gui-appimage` empaqueta el binario ya compilado con las bibliotecas nativas
de OpenGL/X11/Wayland y drivers DRI de respaldo. El binario local se compila con
`make gui-run` en el host actual (Fedora 44/45 incluido); si faltan encabezados
gráficos, el script usa un contenedor Go genérico de respaldo, sin depender de
Rocky.

```bash
make gui-build
make gui-appimage
./dist/TaxiCentralGUI-1.1.0-x86_64.AppImage --appimage-extract-and-run \
  --config "$HOME/.config/taxi-central/config.env"
```

La AppImage incluye también el CLI: use `--cli` para ejecutarlo. Requiere FUSE o
`--appimage-extract-and-run`, y una MariaDB preparada (la GUI no la embebe).

## Pruebas

```bash
# Pruebas unitarias y renderizado headless (sin X11 ni OpenGL)
go test -tags ci ./internal/gui
# Equivalente: ./tests/gui-headless.sh

# Generar capturas reales del renderizado
TAXI_GUI_EVIDENCE_DIR="$PWD/docs/evidencias" \
  go test -tags ci ./internal/gui -run 'TestDispatchBoardRenders|TestNavigationAllPages|TestThemeVariants'
```

Las pruebas usan un backend falso que implementa el mismo contrato `gui.Backend`
que `store.Store`, por lo que no necesitan MariaDB. Además, el binario nativo se
abrió en el escritorio y se verificó el AppImage en el host y en Fedora/Mint con
display compartido.

Evidencia: [`pruebas-gui.txt`](evidencias/pruebas-gui.txt),
[`despacho.png`](evidencias/despacho.png),
[`despacho-oscuro.png`](evidencias/despacho-oscuro.png),
[`clientes.png`](evidencias/clientes.png),
[`conductores.png`](evidencias/conductores.png),
[`vehiculos.png`](evidencias/vehiculos.png),
[`pagos.png`](evidencias/pagos.png),
[`informes.png`](evidencias/informes.png).
