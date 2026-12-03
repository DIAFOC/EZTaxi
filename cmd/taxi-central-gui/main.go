// Sitio de Taxis Central — interfaz gráfica local de despacho.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"taxicentral/internal/config"
	"taxicentral/internal/gui"
	"taxicentral/internal/store"
)

var version = "dev"

func main() {
	var (
		configPath  = flag.String("config", "", "ruta al archivo de configuración local")
		showVersion = flag.Bool("version", false, "muestra la versión y sale")
		healthcheck = flag.Bool("healthcheck", false, "verifica la conexión a MariaDB y sale")
	)
	flag.Parse()
	if *showVersion {
		fmt.Printf("taxi-central-gui %s\n", version)
		return
	}

	cfg, err := config.LoadFile(*configPath)
	if err != nil {
		showStartupError(err, "Revise la configuración o ejecute taxi-setup.")
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	st, err := store.Open(ctx, cfg)
	if err != nil {
		if *healthcheck {
			fmt.Fprintf(os.Stderr, "TAXI_CENTRAL_GUI_FAIL: %v\n", err)
			os.Exit(1)
		}
		showStartupError(err, "No se pudo conectar a MariaDB con la cuenta de aplicación.")
		return
	}
	defer st.Close()

	if *healthcheck {
		info, err := st.GetSessionInfo(context.Background())
		if err != nil {
			fmt.Fprintf(os.Stderr, "TAXI_CENTRAL_GUI_FAIL: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("TAXI_CENTRAL_GUI_OK user=%s database=%s role=%s server=%q\n",
			info.CurrentUser, info.Database, cfg.Role, info.Version)
		return
	}

	application := app.NewWithID("mx.taxi.central")
	window := application.NewWindow("Sitio de Taxis Central — Despacho")
	window.Resize(fyne.NewSize(1280, 800))
	ui := gui.New(st, cfg, application, window)
	ui.Run()
}

func showStartupError(err error, hint string) {
	application := app.NewWithID("mx.taxi.central")
	window := application.NewWindow("Sitio de Taxis Central — Error de conexión")
	window.Resize(fyne.NewSize(760, 360))
	message := widget.NewLabel(fmt.Sprintf("%s\n\n%s\n\nUse --config para indicar el archivo o ejecute taxi-setup.", err, hint))
	message.Wrapping = fyne.TextWrapWord
	window.SetContent(container.NewPadded(message))
	window.ShowAndRun()
}
