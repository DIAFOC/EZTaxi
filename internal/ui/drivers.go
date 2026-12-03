package ui

import (
	"errors"
	"fmt"
	"strings"

	"taxicentral/internal/store"
	"taxicentral/internal/validation"
)

func (a *App) menuDrivers() error {
	for {
		fmt.Fprintln(a.out, "--- CONDUCTORES ---")
		fmt.Fprintln(a.out, "  1) Listar / buscar conductores")
		if a.canWrite {
			fmt.Fprintln(a.out, "  2) Registrar conductor")
			fmt.Fprintln(a.out, "  3) Modificar conductor")
			fmt.Fprintln(a.out, "  4) Cambiar disponibilidad")
			fmt.Fprintln(a.out, "  5) Retirar conductor")
			fmt.Fprintln(a.out, "  6) Reactivar conductor")
		}
		fmt.Fprintln(a.out, "  7) Historial de viajes de un conductor")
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
			if err := a.listDrivers(); err != nil && a.handleAction(err) {
				return ErrEOF
			}
		case "2":
			if !a.canWrite {
				fmt.Fprintln(a.out, "Acción no disponible en modo consulta.")
			} else if err := a.createDriver(); err != nil && a.handleAction(err) {
				return ErrEOF
			}
		case "3":
			if !a.canWrite {
				fmt.Fprintln(a.out, "Acción no disponible en modo consulta.")
			} else if err := a.updateDriver(); err != nil && a.handleAction(err) {
				return ErrEOF
			}
		case "4":
			if !a.canWrite {
				fmt.Fprintln(a.out, "Acción no disponible en modo consulta.")
			} else if err := a.changeDriverAvailability(); err != nil && a.handleAction(err) {
				return ErrEOF
			}
		case "5":
			if !a.canWrite {
				fmt.Fprintln(a.out, "Acción no disponible en modo consulta.")
			} else if err := a.retireDriver(); err != nil && a.handleAction(err) {
				return ErrEOF
			}
		case "6":
			if !a.canWrite {
				fmt.Fprintln(a.out, "Acción no disponible en modo consulta.")
			} else if err := a.reactivateDriver(); err != nil && a.handleAction(err) {
				return ErrEOF
			}
		case "7":
			if err := a.driverHistory(); err != nil && a.handleAction(err) {
				return ErrEOF
			}
		default:
			fmt.Fprintf(a.out, "Opción no válida: %q\n", op)
		}
		fmt.Fprintln(a.out)
	}
}

func (a *App) listDrivers() error {
	search, err := a.text("Buscar por nombre, teléfono o licencia (Enter = todos): ")
	if err != nil {
		return err
	}
	includeInactive, err := a.confirm("¿Incluir conductores retirados?", false)
	if err != nil {
		return err
	}
	rows, err := a.store.ListDrivers(a.ctx, search, includeInactive)
	if err != nil {
		return err
	}
	a.printDrivers(rows)
	return nil
}

func (a *App) createDriver() error {
	fmt.Fprintln(a.out, "Registrar conductor nuevo. Enter vacío cancela.")
	nombre, err := a.requiredText("Nombre completo: ")
	if err != nil {
		return err
	}
	nombre, err = validation.MaxLen("el nombre", nombre, 120)
	if err != nil {
		return err
	}
	telRaw, err := a.requiredText("Teléfono: ")
	if err != nil {
		return err
	}
	telefono, err := validation.ValidatePhone(telRaw)
	if err != nil {
		return err
	}
	licencia, err := a.requiredText("Número de licencia (dato sensible de operación): ")
	if err != nil {
		return err
	}
	licencia = strings.ToUpper(strings.TrimSpace(licencia))
	if len(licencia) < 5 || len(licencia) > 30 {
		return errors.New("la licencia debe tener de 5 a 30 caracteres")
	}
	ok, err := a.confirm(fmt.Sprintf("¿Registrar a %s con licencia %s?", nombre, licencia), true)
	if err != nil {
		return err
	}
	if !ok {
		fmt.Fprintln(a.out, "Operación cancelada.")
		return nil
	}
	id, err := a.store.CreateDriver(a.ctx, nombre, telefono, licencia)
	if err != nil {
		return err
	}
	fmt.Fprintf(a.out, "Conductor registrado con ID %d. Disponible por defecto.\n", id)
	if d, err := a.store.GetDriver(a.ctx, id); err == nil {
		a.printDrivers([]store.DriverRow{d})
	}
	return nil
}

func (a *App) updateDriver() error {
	rows, err := a.store.ListDrivers(a.ctx, "", false)
	if err != nil {
		return err
	}
	a.printDrivers(rows)
	if len(rows) == 0 {
		return errors.New("no hay conductores activos que modificar")
	}
	id, err := a.id("ID de conductor a modificar")
	if err != nil {
		return err
	}
	d, err := a.store.GetDriver(a.ctx, id)
	if err != nil {
		return err
	}
	if d.Activo == 0 {
		return errors.New("el conductor está retirado; reactívelo antes de modificarlo")
	}
	nombre, err := a.textDefault("Nombre completo", d.Nombre)
	if err != nil {
		return err
	}
	if _, err := validation.MaxLen("el nombre", nombre, 120); err != nil {
		return err
	}
	telRaw, err := a.textDefault("Teléfono", d.Telefono)
	if err != nil {
		return err
	}
	telefono, err := validation.ValidatePhone(telRaw)
	if err != nil {
		return err
	}
	licencia, err := a.textDefault("Licencia", d.Licencia)
	if err != nil {
		return err
	}
	licencia = strings.ToUpper(strings.TrimSpace(licencia))
	ok, err := a.confirm("¿Guardar cambios del conductor?", true)
	if err != nil {
		return err
	}
	if !ok {
		fmt.Fprintln(a.out, "Operación cancelada.")
		return nil
	}
	if err := a.store.UpdateDriver(a.ctx, id, nombre, telefono, licencia); err != nil {
		return err
	}
	fmt.Fprintln(a.out, "Conductor actualizado.")
	return nil
}

func (a *App) changeDriverAvailability() error {
	rows, err := a.store.ListDrivers(a.ctx, "", false)
	if err != nil {
		return err
	}
	a.printDrivers(rows)
	id, err := a.id("ID de conductor")
	if err != nil {
		return err
	}
	d, err := a.store.GetDriver(a.ctx, id)
	if err != nil {
		return err
	}
	fmt.Fprintf(a.out, "%s — disponibilidad actual: %s (%s)\n", d.Nombre, yesNo(d.Disponible), d.EstadoOperativo)
	fmt.Fprintln(a.out, "  1) Marcar disponible")
	fmt.Fprintln(a.out, "  2) Marcar no disponible")
	op, err := a.readLine("Opción: ")
	if err != nil {
		return err
	}
	var disponible bool
	switch op {
	case "1":
		disponible = true
	case "2":
		disponible = false
	default:
		return errors.New("opción inválida")
	}
	if err := a.store.SetDriverAvailability(a.ctx, id, disponible); err != nil {
		return err
	}
	fmt.Fprintln(a.out, "Disponibilidad actualizada. Nota: iniciar un viaje la desactiva automáticamente y completarlo/cancelarlo la restablece.")
	return nil
}

func (a *App) retireDriver() error {
	id, err := a.id("ID de conductor a retirar")
	if err != nil {
		return err
	}
	d, err := a.store.GetDriver(a.ctx, id)
	if err != nil {
		return err
	}
	if d.Activo == 0 {
		return errors.New("el conductor ya está retirado")
	}
	motivo, err := a.requiredText("Motivo del retiro: ")
	if err != nil {
		return err
	}
	motivo, err = validation.MaxLen("el motivo", motivo, 200)
	if err != nil {
		return err
	}
	fmt.Fprintf(a.out, "Conductor: %s — licencia %s\n", d.Nombre, d.Licencia)
	ok, err := a.confirm("¿Retirar de servicio sin borrar su historial?", false)
	if err != nil {
		return err
	}
	if !ok {
		return nil
	}
	if err := a.store.RetireDriver(a.ctx, id, motivo); err != nil {
		return err
	}
	fmt.Fprintf(a.out, "Conductor %d retirado; historial conservado.\n", id)
	return nil
}

func (a *App) reactivateDriver() error {
	id, err := a.id("ID de conductor a reactivar")
	if err != nil {
		return err
	}
	ok, err := a.confirm("¿Reactivar este conductor como disponible?", true)
	if err != nil {
		return err
	}
	if !ok {
		return nil
	}
	if err := a.store.ReactivateDriver(a.ctx, id); err != nil {
		return err
	}
	fmt.Fprintf(a.out, "Conductor %d reactivado y disponible.\n", id)
	return nil
}

func (a *App) driverHistory() error {
	id, err := a.id("ID de conductor")
	if err != nil {
		return err
	}
	d, err := a.store.GetDriver(a.ctx, id)
	if err != nil {
		return err
	}
	fmt.Fprintf(a.out, "Historial de %s (licencia %s), %d viajes.\n", d.Nombre, d.Licencia, d.ViajesHistoricos)
	trips, err := a.store.TripsByDriver(a.ctx, id)
	if err != nil {
		return err
	}
	a.printTrips(trips)

	ok, err := a.confirm("¿Calcular viajes e ingresos de un periodo con funciones almacenadas?", false)
	if err != nil {
		return err
	}
	if !ok {
		return nil
	}
	desde, err := a.date("Fecha desde (AAAA-MM-DD)", false)
	if err != nil {
		return err
	}
	hasta, err := a.date("Fecha hasta (AAAA-MM-DD)", false)
	if err != nil {
		return err
	}
	if hasta.Before(desde) {
		return errors.New("la fecha final no puede ser anterior a la inicial")
	}
	summary, err := a.store.DriverSummaryForPeriod(a.ctx, id, desde, hasta)
	if err != nil {
		return err
	}
	fmt.Fprintf(a.out, "Periodo %s a %s: %d viajes completados, ingresos %s (funciones almacenadas).\n",
		fmtDate(desde), fmtDate(hasta), summary.Viajes, money(summary.Ingresos))
	return nil
}
