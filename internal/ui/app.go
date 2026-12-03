// Package ui implementa el menú de consola del sistema.
package ui

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"taxicentral/internal/config"
	"taxicentral/internal/store"
)

// App mantiene la sesión de consola.
type App struct {
	store    *store.Store
	cfg      *config.Config
	reader   *bufio.Reader
	out      io.Writer
	canWrite bool
	ctx      context.Context
}

// New crea la interfaz.
func New(st *store.Store, cfg *config.Config, in io.Reader, out io.Writer) *App {
	return &App{
		store:    st,
		cfg:      cfg,
		reader:   bufio.NewReader(in),
		out:      out,
		canWrite: cfg.CanWrite(),
		ctx:      context.Background(),
	}
}

// Run inicia el menú principal.
func (a *App) Run(ctx context.Context) error {
	a.ctx = ctx
	info, err := a.store.GetSessionInfo(ctx)
	if err != nil {
		return err
	}

	fmt.Fprintln(a.out, strings.Repeat("=", 74))
	fmt.Fprintln(a.out, "  SITIO DE TAXIS CENTRAL — Sistema de despacho y cobros")
	fmt.Fprintln(a.out, strings.Repeat("=", 74))
	fmt.Fprintf(a.out, "Cuenta de base de datos: %s\n", info.CurrentUser)
	fmt.Fprintf(a.out, "Base de datos:           %s\n", info.Database)
	fmt.Fprintf(a.out, "Servidor:                %s\n", info.Version)
	fmt.Fprintf(a.out, "Hora del servidor:       %s\n", info.ServerTime.Format("2006-01-02 15:04:05"))
	if a.canWrite {
		fmt.Fprintln(a.out, "Rol de aplicación:       OPERADOR (escritura habilitada)")
	} else {
		fmt.Fprintln(a.out, "Rol de aplicación:       CONSULTA (solo lectura; acciones de escritura ocultas)")
	}
	fmt.Fprintln(a.out, "Regla de traslape:       ventana fija de 60 minutos por viaje")
	fmt.Fprintln(a.out)

	for {
		fmt.Fprintln(a.out, "--- MENÚ PRINCIPAL ---")
		fmt.Fprintln(a.out, "  1) Clientes")
		fmt.Fprintln(a.out, "  2) Conductores")
		fmt.Fprintln(a.out, "  3) Vehículos")
		fmt.Fprintln(a.out, "  4) Viajes y asignaciones")
		fmt.Fprintln(a.out, "  5) Pagos")
		fmt.Fprintln(a.out, "  6) Consultas e informes")
		fmt.Fprintln(a.out, "  7) Tarifas")
		fmt.Fprintln(a.out, "  0) Salir")
		op, err := a.readLine("Opción: ")
		if err != nil {
			if errors.Is(err, ErrEOF) {
				fmt.Fprintln(a.out, "\nEntrada finalizada. Saliendo.")
				return nil
			}
			return err
		}
		var actionErr error
		switch op {
		case "1":
			actionErr = a.menuClients()
		case "2":
			actionErr = a.menuDrivers()
		case "3":
			actionErr = a.menuVehicles()
		case "4":
			actionErr = a.menuTrips()
		case "5":
			actionErr = a.menuPayments()
		case "6":
			actionErr = a.menuReports()
		case "7":
			actionErr = a.menuTariffs()
		case "0", "q", "salir":
			fmt.Fprintln(a.out, "Hasta luego.")
			return nil
		case "":
			continue
		default:
			fmt.Fprintf(a.out, "Opción no válida: %q\n\n", op)
			continue
		}
		if actionErr != nil {
			if errors.Is(actionErr, ErrEOF) {
				fmt.Fprintln(a.out, "\nEntrada finalizada. Saliendo.")
				return nil
			}
			fmt.Fprintln(a.out, "Error:", actionErr)
		}
		fmt.Fprintln(a.out)
	}
}

// handleAction normaliza el resultado de una acción de menú.
// Devuelve true si el menú debe salir (fin de entrada).
func (a *App) handleAction(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, ErrCancel) {
		fmt.Fprintln(a.out, "Operación cancelada.")
		return false
	}
	if errors.Is(err, ErrEOF) {
		return true
	}
	fmt.Fprintln(a.out, "Error:", err)
	return false
}

func (a *App) textDefault(prompt, current string) (string, error) {
	v, err := a.readLine(fmt.Sprintf("%s [%s]: ", prompt, current))
	if err != nil {
		return "", err
	}
	if v == "" {
		return current, nil
	}
	return strings.TrimSpace(v), nil
}

func (a *App) optionalDefaultText(prompt, current string) (string, error) {
	v, err := a.readLine(fmt.Sprintf("%s [%s] (escriba - para borrar): ", prompt, current))
	if err != nil {
		return "", err
	}
	if v == "" {
		return current, nil
	}
	if v == "-" {
		return "", nil
	}
	return strings.TrimSpace(v), nil
}

func (a *App) timeoutContext() (context.Context, context.CancelFunc) {
	return context.WithTimeout(a.ctx, 30*time.Second)
}
