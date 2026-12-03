package ui

import (
	"errors"
	"fmt"
	"strings"

	"taxicentral/internal/store"
	"taxicentral/internal/validation"
)

func (a *App) menuClients() error {
	for {
		fmt.Fprintln(a.out, "--- CLIENTES ---")
		fmt.Fprintln(a.out, "  1) Listar / buscar clientes")
		if a.canWrite {
			fmt.Fprintln(a.out, "  2) Registrar cliente")
			fmt.Fprintln(a.out, "  3) Modificar cliente")
			fmt.Fprintln(a.out, "  4) Retirar cliente")
			fmt.Fprintln(a.out, "  5) Reactivar cliente")
		}
		fmt.Fprintln(a.out, "  6) Historial de viajes de un cliente")
		fmt.Fprintln(a.out, "  0) Volver")
		op, err := a.readLine("Opción: ")
		if err != nil {
			if errors.Is(err, ErrEOF) {
				return ErrEOF
			}
			return err
		}
		switch op {
		case "0", "":
			if op == "" {
				continue
			}
			return nil
		case "1":
			if err := a.listClients(); err != nil && a.handleAction(err) {
				return ErrEOF
			}
		case "2":
			if !a.canWrite {
				fmt.Fprintln(a.out, "Acción no disponible en modo consulta.")
			} else if err := a.createClient(); err != nil && a.handleAction(err) {
				return ErrEOF
			}
		case "3":
			if !a.canWrite {
				fmt.Fprintln(a.out, "Acción no disponible en modo consulta.")
			} else if err := a.updateClient(); err != nil && a.handleAction(err) {
				return ErrEOF
			}
		case "4":
			if !a.canWrite {
				fmt.Fprintln(a.out, "Acción no disponible en modo consulta.")
			} else if err := a.retireClient(); err != nil && a.handleAction(err) {
				return ErrEOF
			}
		case "5":
			if !a.canWrite {
				fmt.Fprintln(a.out, "Acción no disponible en modo consulta.")
			} else if err := a.reactivateClient(); err != nil && a.handleAction(err) {
				return ErrEOF
			}
		case "6":
			if err := a.clientHistory(); err != nil && a.handleAction(err) {
				return ErrEOF
			}
		default:
			fmt.Fprintf(a.out, "Opción no válida: %q\n", op)
		}
		fmt.Fprintln(a.out)
	}
}

func (a *App) listClients() error {
	search, err := a.text("Buscar por nombre o teléfono (Enter = todos): ")
	if err != nil {
		return err
	}
	includeInactive, err := a.confirm("¿Incluir clientes retirados?", false)
	if err != nil {
		return err
	}
	rows, err := a.store.ListClients(a.ctx, search, includeInactive)
	if err != nil {
		return err
	}
	a.printClients(rows)
	return nil
}

func (a *App) createClient() error {
	fmt.Fprintln(a.out, "Registrar cliente nuevo. Enter vacío cancela.")
	nombre, err := a.requiredText("Nombre completo: ")
	if err != nil {
		return err
	}
	nombre, err = validation.MaxLen("el nombre", nombre, 120)
	if err != nil {
		return err
	}
	telRaw, err := a.requiredText("Teléfono (se conservarán solo dígitos): ")
	if err != nil {
		return err
	}
	telefono, err := validation.ValidatePhone(telRaw)
	if err != nil {
		return err
	}
	direccion, err := a.text("Dirección (opcional): ")
	if err != nil {
		return err
	}
	direccion, err = validation.MaxLen("la dirección", direccion, 200)
	if err != nil {
		return err
	}
	ok, err := a.confirm(fmt.Sprintf("¿Registrar a %s con teléfono %s?", nombre, telefono), true)
	if err != nil {
		return err
	}
	if !ok {
		fmt.Fprintln(a.out, "Operación cancelada.")
		return nil
	}
	id, err := a.store.CreateClient(a.ctx, nombre, telefono, direccion)
	if err != nil {
		return err
	}
	fmt.Fprintf(a.out, "Cliente registrado con ID %d.\n", id)
	if c, err := a.store.GetClient(a.ctx, id); err == nil {
		a.printClients([]store.ClientRow{c})
	}
	return nil
}

func (a *App) updateClient() error {
	rows, err := a.store.ListClients(a.ctx, "", false)
	if err != nil {
		return err
	}
	a.printClients(rows)
	if len(rows) == 0 {
		return errors.New("no hay clientes activos que modificar")
	}
	id, err := a.id("ID de cliente a modificar")
	if err != nil {
		return err
	}
	c, err := a.store.GetClient(a.ctx, id)
	if err != nil {
		return err
	}
	if c.Activo == 0 {
		return errors.New("el cliente está retirado; reactívelo antes de modificarlo")
	}
	nombre, err := a.textDefault("Nombre completo", c.Nombre)
	if err != nil {
		return err
	}
	nombre, err = validation.MaxLen("el nombre", nombre, 120)
	if err != nil {
		return err
	}
	if strings.TrimSpace(nombre) == "" {
		return errors.New("el nombre no puede quedar vacío")
	}
	telRaw, err := a.textDefault("Teléfono", c.Telefono)
	if err != nil {
		return err
	}
	telefono, err := validation.ValidatePhone(telRaw)
	if err != nil {
		return err
	}
	direccion, err := a.optionalDefaultText("Dirección", c.Direccion.String)
	if err != nil {
		return err
	}
	direccion, err = validation.MaxLen("la dirección", direccion, 200)
	if err != nil {
		return err
	}
	ok, err := a.confirm("¿Guardar cambios del cliente?", true)
	if err != nil {
		return err
	}
	if !ok {
		fmt.Fprintln(a.out, "Operación cancelada.")
		return nil
	}
	if err := a.store.UpdateClient(a.ctx, id, nombre, telefono, direccion); err != nil {
		return err
	}
	fmt.Fprintln(a.out, "Cliente actualizado.")
	return nil
}

func (a *App) retireClient() error {
	id, err := a.id("ID de cliente a retirar")
	if err != nil {
		return err
	}
	c, err := a.store.GetClient(a.ctx, id)
	if err != nil {
		return err
	}
	if c.Activo == 0 {
		return errors.New("el cliente ya está retirado")
	}
	motivo, err := a.requiredText("Motivo del retiro (se conservará el historial): ")
	if err != nil {
		return err
	}
	motivo, err = validation.MaxLen("el motivo", motivo, 200)
	if err != nil {
		return err
	}
	fmt.Fprintf(a.out, "Cliente: %s — %s\n", c.Nombre, c.Telefono)
	ok, err := a.confirm("¿Retirar de uso a este cliente sin borrar su historial?", false)
	if err != nil {
		return err
	}
	if !ok {
		fmt.Fprintln(a.out, "Operación cancelada.")
		return nil
	}
	if err := a.store.RetireClient(a.ctx, id, motivo); err != nil {
		return err
	}
	fmt.Fprintf(a.out, "Cliente %d retirado; historial conservado.\n", id)
	return nil
}

func (a *App) reactivateClient() error {
	id, err := a.id("ID de cliente a reactivar")
	if err != nil {
		return err
	}
	ok, err := a.confirm("¿Reactivar este cliente?", true)
	if err != nil {
		return err
	}
	if !ok {
		return nil
	}
	if err := a.store.ReactivateClient(a.ctx, id); err != nil {
		return err
	}
	fmt.Fprintf(a.out, "Cliente %d reactivado.\n", id)
	return nil
}

func (a *App) clientHistory() error {
	id, err := a.id("ID de cliente")
	if err != nil {
		return err
	}
	c, err := a.store.GetClient(a.ctx, id)
	if err != nil {
		return err
	}
	fmt.Fprintf(a.out, "Historial de %s (%s), %d viajes.\n", c.Nombre, c.Telefono, c.ViajesHistoricos)
	trips, err := a.store.TripsByClient(a.ctx, id)
	if err != nil {
		return err
	}
	a.printTrips(trips)
	return nil
}
