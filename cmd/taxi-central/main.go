// Sitio de Taxis Central — programa de consola.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"taxicentral/internal/config"
	"taxicentral/internal/store"
	"taxicentral/internal/ui"
)

var version = "dev"

func main() {
	var (
		configPath  = flag.String("config", "", "ruta al archivo de configuración local (por defecto ~/.config/taxi-central/config.env)")
		healthcheck = flag.Bool("healthcheck", false, "verifica la conexión y sale (para pruebas de portabilidad)")
		showVersion = flag.Bool("version", false, "muestra la versión y sale")
	)
	flag.Parse()

	if *showVersion {
		fmt.Printf("taxi-central %s\n", version)
		return
	}

	cfg, err := config.LoadFile(*configPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error de configuración:", err)
		fmt.Fprintln(os.Stderr, "Ejecute taxi-setup para preparar la base y generar la configuración local.")
		os.Exit(1)
	}

	ctx := context.Background()
	openCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	st, err := store.Open(openCtx, cfg)
	if err != nil {
		if *healthcheck {
			fmt.Fprintf(os.Stderr, "TAXI_CENTRAL_FAIL: %v\n", err)
		} else {
			fmt.Fprintln(os.Stderr, "Error de conexión:", err)
		}
		os.Exit(1)
	}
	defer st.Close()

	if *healthcheck {
		info, err := st.GetSessionInfo(ctx)
		if err != nil {
			fmt.Fprintf(os.Stderr, "TAXI_CENTRAL_FAIL: %v\n", err)
			os.Exit(1)
		}
		var n int
		if err := st.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM vw_tarifas`).Scan(&n); err != nil {
			fmt.Fprintf(os.Stderr, "TAXI_CENTRAL_FAIL: no se pudo leer una vista: %v\n", err)
			os.Exit(1)
		}
		write := "no"
		if cfg.CanWrite() {
			write = "si"
		}
		fmt.Printf("TAXI_CENTRAL_OK user=%s database=%s role=%s write=%s server=%q\n",
			info.CurrentUser, info.Database, cfg.Role, write, info.Version)
		return
	}

	app := ui.New(st, cfg, os.Stdin, os.Stdout)
	if err := app.Run(ctx); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}
