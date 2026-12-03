package ui

import (
	"errors"
	"fmt"

	"taxicentral/internal/store"
	"taxicentral/internal/validation"
)

func (a *App) menuVehicles() error {
	for {
		fmt.Fprintln(a.out, "--- VEHÍCULOS ---")
		fmt.Fprintln(a.out, "  1) Listar / buscar vehículos")
		if a.canWrite {
			fmt.Fprintln(a.out, "  2) Registrar vehículo")
			fmt.Fprintln(a.out, "  3) Modificar vehículo")
			fmt.Fprintln(a.out, "  4) Cambiar disponibilidad")
			fmt.Fprintln(a.out, "  5) Retirar vehículo")
			fmt.Fprintln(a.out, "  6) Reactivar vehículo")
		}
		fmt.Fprintln(a.out, "  7) Historial de viajes de un vehículo")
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
			if err := a.listVehicles(); err != nil && a.handleAction(err) {
				return ErrEOF
			}
		case "2":
			if !a.canWrite {
				fmt.Fprintln(a.out, "Acción no disponible en modo consulta.")
			} else if err := a.createVehicle(); err != nil && a.handleAction(err) {
				return ErrEOF
			}
		case "3":
			if !a.canWrite {
				fmt.Fprintln(a.out, "Acción no disponible en modo consulta.")
			} else if err := a.updateVehicle(); err != nil && a.handleAction(err) {
				return ErrEOF
			}
		case "4":
			if !a.canWrite {
				fmt.Fprintln(a.out, "Acción no disponible en modo consulta.")
			} else if err := a.changeVehicleAvailability(); err != nil && a.handleAction(err) {
				return ErrEOF
			}
		case "5":
			if !a.canWrite {
				fmt.Fprintln(a.out, "Acción no disponible en modo consulta.")
			} else if err := a.retireVehicle(); err != nil && a.handleAction(err) {
				return ErrEOF
			}
		case "6":
			if !a.canWrite {
				fmt.Fprintln(a.out, "Acción no disponible en modo consulta.")
			} else if err := a.reactivateVehicle(); err != nil && a.handleAction(err) {
				return ErrEOF
			}
		case "7":
			if err := a.vehicleHistory(); err != nil && a.handleAction(err) {
				return ErrEOF
			}
		default:
			fmt.Fprintf(a.out, "Opción no válida: %q\n", op)
		}
		fmt.Fprintln(a.out)
	}
}

func (a *App) listVehicles() error {
	search, err := a.text("Buscar por placa, marca o modelo (Enter = todos): ")
	if err != nil {
		return err
	}
	includeInactive, err := a.confirm("¿Incluir vehículos retirados?", false)
	if err != nil {
		return err
	}
	rows, err := a.store.ListVehicles(a.ctx, search, includeInactive)
	if err != nil {
		return err
	}
	a.printVehicles(rows)
	return nil
}

func (a *App) createVehicle() error {
	fmt.Fprintln(a.out, "Registrar vehículo nuevo. Enter vacío cancela.")
	placaRaw, err := a.requiredText("Placa (estándar CDMX; se normaliza): ")
	if err != nil {
		return err
	}
	placa, err := validation.ValidatePlate(placaRaw)
	if err != nil {
		return err
	}
	marca, err := a.requiredText("Marca: ")
	if err != nil {
		return err
	}
	modelo, err := a.requiredText("Modelo: ")
	if err != nil {
		return err
	}
	capacidad, err := a.integer("Capacidad de pasajeros (1-8)", 4)
	if err != nil {
		return err
	}
	if capacidad < 1 || capacidad > 8 {
		return errors.New("la capacidad debe estar entre 1 y 8")
	}
	ok, err := a.confirm(fmt.Sprintf("¿Registrar vehículo placa %s (%s %s), capacidad %d?", placa, marca, modelo, capacidad), true)
	if err != nil {
		return err
	}
	if !ok {
		return nil
	}
	id, err := a.store.CreateVehicle(a.ctx, placa, marca, modelo, capacidad)
	if err != nil {
		return err
	}
	fmt.Fprintf(a.out, "Vehículo registrado con ID %d.\n", id)
	if v, err := a.store.GetVehicle(a.ctx, id); err == nil {
		a.printVehicles([]store.VehicleRow{v})
	}
	return nil
}

func (a *App) updateVehicle() error {
	rows, err := a.store.ListVehicles(a.ctx, "", false)
	if err != nil {
		return err
	}
	a.printVehicles(rows)
	if len(rows) == 0 {
		return errors.New("no hay vehículos activos que modificar")
	}
	id, err := a.id("ID de vehículo a modificar")
	if err != nil {
		return err
	}
	v, err := a.store.GetVehicle(a.ctx, id)
	if err != nil {
		return err
	}
	if v.Activo == 0 {
		return errors.New("el vehículo está retirado; reactívelo antes de modificarlo")
	}
	placaRaw, err := a.textDefault("Placa", v.Placa)
	if err != nil {
		return err
	}
	placa, err := validation.ValidatePlate(placaRaw)
	if err != nil {
		return err
	}
	marca, err := a.textDefault("Marca", v.Marca)
	if err != nil {
		return err
	}
	modelo, err := a.textDefault("Modelo", v.Modelo)
	if err != nil {
		return err
	}
	capacidad, err := a.integer("Capacidad de pasajeros (1-8)", v.Capacidad)
	if err != nil {
		return err
	}
	if capacidad < 1 || capacidad > 8 {
		return errors.New("la capacidad debe estar entre 1 y 8")
	}
	ok, err := a.confirm("¿Guardar cambios del vehículo?", true)
	if err != nil {
		return err
	}
	if !ok {
		return nil
	}
	if err := a.store.UpdateVehicle(a.ctx, id, placa, marca, modelo, capacidad); err != nil {
		return err
	}
	fmt.Fprintln(a.out, "Vehículo actualizado.")
	return nil
}

func (a *App) changeVehicleAvailability() error {
	rows, err := a.store.ListVehicles(a.ctx, "", false)
	if err != nil {
		return err
	}
	a.printVehicles(rows)
	id, err := a.id("ID de vehículo")
	if err != nil {
		return err
	}
	v, err := a.store.GetVehicle(a.ctx, id)
	if err != nil {
		return err
	}
	fmt.Fprintf(a.out, "%s %s (%s) — disponibilidad actual: %s\n", v.Marca, v.Modelo, v.Placa, yesNo(v.Disponible))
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
	if err := a.store.SetVehicleAvailability(a.ctx, id, disponible); err != nil {
		return err
	}
	fmt.Fprintln(a.out, "Disponibilidad actualizada. Nota: iniciar un viaje la desactiva automáticamente y completarlo/cancelarlo la restablece.")
	return nil
}

func (a *App) retireVehicle() error {
	id, err := a.id("ID de vehículo a retirar")
	if err != nil {
		return err
	}
	v, err := a.store.GetVehicle(a.ctx, id)
	if err != nil {
		return err
	}
	if v.Activo == 0 {
		return errors.New("el vehículo ya está retirado")
	}
	motivo, err := a.requiredText("Motivo del retiro: ")
	if err != nil {
		return err
	}
	motivo, err = validation.MaxLen("el motivo", motivo, 200)
	if err != nil {
		return err
	}
	fmt.Fprintf(a.out, "Vehículo: %s %s — placa %s\n", v.Marca, v.Modelo, v.Placa)
	ok, err := a.confirm("¿Retirar de servicio sin borrar su historial?", false)
	if err != nil {
		return err
	}
	if !ok {
		return nil
	}
	if err := a.store.RetireVehicle(a.ctx, id, motivo); err != nil {
		return err
	}
	fmt.Fprintf(a.out, "Vehículo %d retirado; historial conservado y placa activa liberada.\n", id)
	return nil
}

func (a *App) reactivateVehicle() error {
	id, err := a.id("ID de vehículo a reactivar")
	if err != nil {
		return err
	}
	ok, err := a.confirm("¿Reactivar este vehículo como disponible?", true)
	if err != nil {
		return err
	}
	if !ok {
		return nil
	}
	if err := a.store.ReactivateVehicle(a.ctx, id); err != nil {
		return err
	}
	fmt.Fprintf(a.out, "Vehículo %d reactivado y disponible.\n", id)
	return nil
}

func (a *App) vehicleHistory() error {
	id, err := a.id("ID de vehículo")
	if err != nil {
		return err
	}
	v, err := a.store.GetVehicle(a.ctx, id)
	if err != nil {
		return err
	}
	fmt.Fprintf(a.out, "Historial de %s %s, placa %s: %d viajes.\n", v.Marca, v.Modelo, v.Placa, v.ViajesHistoricos)
	trips, err := a.store.TripsByVehicle(a.ctx, id)
	if err != nil {
		return err
	}
	a.printTrips(trips)
	return nil
}
