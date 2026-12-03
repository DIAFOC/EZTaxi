package ui

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"taxicentral/internal/store"
	"taxicentral/internal/validation"
)

func (a *App) menuTrips() error {
	for {
		fmt.Fprintln(a.out, "--- VIAJES Y ASIGNACIONES ---")
		if a.canWrite {
			fmt.Fprintln(a.out, "  1) Registrar solicitud de viaje")
		}
		fmt.Fprintln(a.out, "  2) Buscar / listar viajes")
		fmt.Fprintln(a.out, "  3) Ver detalle de un viaje")
		if a.canWrite {
			fmt.Fprintln(a.out, "  4) Asignar conductor y vehículo")
			fmt.Fprintln(a.out, "  5) Iniciar viaje (pasar a EN CURSO)")
			fmt.Fprintln(a.out, "  6) Completar viaje")
			fmt.Fprintln(a.out, "  7) Cancelar viaje")
			fmt.Fprintln(a.out, "  8) Editar solicitud (solo SOLICITADO)")
		}
		fmt.Fprintln(a.out, "  9) Ver viajes pendientes de asignación")
		fmt.Fprintln(a.out, "  0) Volver")
		op, err := a.readLine("Opción: ")
		if err != nil {
			if errors.Is(err, ErrEOF) {
				return ErrEOF
			}
			return err
		}
		var actionErr error
		switch op {
		case "0", "":
			if op == "" {
				continue
			}
			return nil
		case "1":
			if !a.canWrite {
				fmt.Fprintln(a.out, "Acción no disponible en modo consulta.")
			} else {
				actionErr = a.createTripRequest()
			}
		case "2":
			actionErr = a.searchTrips()
		case "3":
			actionErr = a.tripDetail()
		case "4":
			if !a.canWrite {
				fmt.Fprintln(a.out, "Acción no disponible en modo consulta.")
			} else {
				actionErr = a.assignTrip()
			}
		case "5":
			if !a.canWrite {
				fmt.Fprintln(a.out, "Acción no disponible en modo consulta.")
			} else {
				actionErr = a.startTrip()
			}
		case "6":
			if !a.canWrite {
				fmt.Fprintln(a.out, "Acción no disponible en modo consulta.")
			} else {
				actionErr = a.completeTrip()
			}
		case "7":
			if !a.canWrite {
				fmt.Fprintln(a.out, "Acción no disponible en modo consulta.")
			} else {
				actionErr = a.cancelTrip()
			}
		case "8":
			if !a.canWrite {
				fmt.Fprintln(a.out, "Acción no disponible en modo consulta.")
			} else {
				actionErr = a.editTrip()
			}
		case "9":
			actionErr = a.pendingTrips()
		default:
			fmt.Fprintf(a.out, "Opción no válida: %q\n", op)
		}
		if actionErr != nil && a.handleAction(actionErr) {
			return ErrEOF
		}
		fmt.Fprintln(a.out)
	}
}

func (a *App) createTripRequest() error {
	fmt.Fprintln(a.out, "Nueva solicitud de viaje. Enter vacío cancela.")
	clients, err := a.store.ListClients(a.ctx, "", false)
	if err != nil {
		return err
	}
	a.printClients(clients)
	rawID, err := a.readLine("ID de cliente (0 = cliente ocasional): ")
	if err != nil {
		return err
	}
	if strings.TrimSpace(rawID) == "" {
		return ErrCancel
	}
	clientID, err := validation.OptionalID(rawID)
	if err != nil {
		return err
	}

	in := store.TripInput{}
	telefonoDefault := ""
	if clientID > 0 {
		c, err := a.store.GetClient(a.ctx, clientID)
		if err != nil {
			return err
		}
		if c.Activo == 0 {
			return errors.New("el cliente está retirado; seleccione un cliente activo u ocasional")
		}
		if c.UltimoViaje.Valid {
			fmt.Fprintf(a.out, "Cliente: %s — %s — último viaje %s\n",
				c.Nombre, c.Telefono, nullTime(c.UltimoViaje))
		} else {
			fmt.Fprintf(a.out, "Cliente: %s — %s — sin viajes previos\n", c.Nombre, c.Telefono)
		}
		in.IDCliente = sql.NullInt64{Int64: clientID, Valid: true}
		telefonoDefault = c.Telefono
	}

	rawTel := ""
	if strings.TrimSpace(telefonoDefault) == "" {
		rawTel, err = a.requiredText("Teléfono de contacto (obligatorio para ocasional): ")
		if err != nil {
			return err
		}
	} else {
		rawTel, err = a.textDefault("Teléfono de contacto", telefonoDefault)
		if err != nil {
			return err
		}
	}
	telefono, err := validation.ValidatePhone(rawTel)
	if err != nil {
		return err
	}
	in.Telefono = telefono

	in.Origen, err = a.requiredText("Lugar de origen: ")
	if err != nil {
		return err
	}
	in.Origen, err = validation.MaxLen("el origen", in.Origen, 200)
	if err != nil {
		return err
	}
	in.Destino, err = a.requiredText("Destino: ")
	if err != nil {
		return err
	}
	in.Destino, err = validation.MaxLen("el destino", in.Destino, 200)
	if err != nil {
		return err
	}
	in.Pasajeros, err = a.integer("Número de pasajeros (1-8)", 1)
	if err != nil {
		return err
	}
	if in.Pasajeros < 1 || in.Pasajeros > 8 {
		return errors.New("los pasajeros deben ser entre 1 y 8")
	}

	fmt.Fprintln(a.out, "Modalidad:")
	fmt.Fprintln(a.out, "  1) INMEDIATO")
	fmt.Fprintln(a.out, "  2) PROGRAMADO")
	modo, err := a.readLine("Opción: ")
	if err != nil {
		return err
	}
	switch modo {
	case "1":
		in.Modalidad = "INMEDIATO"
		in.FechaSolicitada = time.Now()
	default:
		if modo != "2" {
			return errors.New("modalidad inválida")
		}
		in.Modalidad = "PROGRAMADO"
		in.FechaSolicitada, err = a.dateTime("Fecha y hora solicitada (AAAA-MM-DD HH:MM)", false)
		if err != nil {
			return err
		}
		if !in.FechaSolicitada.After(time.Now()) {
			return errors.New("un viaje programado debe tener fecha y hora futuras")
		}
	}

	tariffs, err := a.store.ListTariffs(a.ctx, false)
	if err != nil {
		return err
	}
	a.printTariffs(tariffs)
	rawTariff, err := a.readLine("Tarifa de referencia (ID, 0 = solo importe manual): ")
	if err != nil {
		return err
	}
	hasDefaultAmount := false
	defaultAmount := 0.0
	if strings.TrimSpace(rawTariff) != "" {
		tariffID, err := validation.OptionalID(rawTariff)
		if err != nil {
			return err
		}
		if tariffID > 0 {
			t, err := a.store.GetTariff(a.ctx, tariffID)
			if err != nil {
				return err
			}
			if t.Activa == 0 {
				return errors.New("la tarifa de referencia está inactiva")
			}
			in.IDTarifa = sql.NullInt64{Int64: tariffID, Valid: true}
			defaultAmount = t.Monto
			hasDefaultAmount = true
		}
	}
	in.TarifaAcordada, err = a.amount("Importe acordado en MXN", defaultAmount, hasDefaultAmount)
	if err != nil {
		return err
	}

	fmt.Fprintf(a.out, "Resumen: %s → %s, %s, %d pasajero(s), contacto %s, tarifa %s\n",
		in.Origen, in.Destino, in.Modalidad, in.Pasajeros, in.Telefono, money(in.TarifaAcordada))
	if in.IDCliente.Valid {
		fmt.Fprintf(a.out, "Cliente registrado ID %d. Ventana de traslape: 60 minutos.\n", in.IDCliente.Int64)
	} else {
		fmt.Fprintln(a.out, "Cliente ocasional sin cuenta permanente. Ventana de traslape: 60 minutos.")
	}
	ok, err := a.confirm("¿Registrar la solicitud?", true)
	if err != nil {
		return err
	}
	if !ok {
		return nil
	}
	id, err := a.store.CreateTrip(a.ctx, in)
	if err != nil {
		return err
	}
	fmt.Fprintf(a.out, "Solicitud registrada con ID %d en estado SOLICITADO.\n", id)
	if t, err := a.store.GetTrip(a.ctx, id); err == nil {
		a.printTripDetail(t)
	}
	return nil
}

func (a *App) searchTrips() error {
	fmt.Fprintln(a.out, "Estado:")
	fmt.Fprintln(a.out, "  1) Todos")
	fmt.Fprintln(a.out, "  2) SOLICITADO")
	fmt.Fprintln(a.out, "  3) ASIGNADO")
	fmt.Fprintln(a.out, "  4) EN_CURSO")
	fmt.Fprintln(a.out, "  5) COMPLETADO")
	fmt.Fprintln(a.out, "  6) CANCELADO")
	estadoOp, err := a.readLine("Opción: ")
	if err != nil {
		return err
	}
	estados := map[string]string{
		"1": "", "2": "SOLICITADO", "3": "ASIGNADO",
		"4": "EN_CURSO", "5": "COMPLETADO", "6": "CANCELADO",
	}
	estado, ok := estados[estadoOp]
	if !ok {
		return errors.New("opción de estado inválida")
	}
	texto, err := a.text("Cliente o teléfono (Enter = todos): ")
	if err != nil {
		return err
	}
	conductor, err := a.text("Conductor (Enter = todos): ")
	if err != nil {
		return err
	}
	placa, err := a.text("Placa (Enter = todas): ")
	if err != nil {
		return err
	}
	desde, err := a.date("Fecha desde (AAAA-MM-DD, Enter = sin límite)", true)
	if err != nil {
		return err
	}
	hasta, err := a.date("Fecha hasta (AAAA-MM-DD, Enter = sin límite)", true)
	if err != nil {
		return err
	}
	if !desde.IsZero() && !hasta.IsZero() && hasta.Before(desde) {
		return errors.New("la fecha final no puede ser anterior a la inicial")
	}
	rows, err := a.store.ListTrips(a.ctx, store.TripFilter{
		Estado: estado, Texto: texto, Conductor: conductor, Placa: placa,
		Desde: desde, Hasta: hasta,
	})
	if err != nil {
		return err
	}
	a.printTrips(rows)
	fmt.Fprintf(a.out, "%d viaje(s).\n", len(rows))
	return nil
}

func (a *App) tripDetail() error {
	id, err := a.id("ID de viaje")
	if err != nil {
		return err
	}
	t, err := a.store.GetTrip(a.ctx, id)
	if err != nil {
		return err
	}
	a.printTripDetail(t)
	return nil
}

func (a *App) assignTrip() error {
	pending, err := a.store.PendingTrips(a.ctx)
	if err != nil {
		return err
	}
	a.printTrips(pending)
	if len(pending) == 0 {
		return errors.New("no hay viajes pendientes de asignación")
	}
	drivers, err := a.store.ListAvailableDrivers(a.ctx)
	if err != nil {
		return err
	}
	fmt.Fprintln(a.out, "Conductores disponibles en este momento:")
	a.printDrivers(drivers)
	vehicles, err := a.store.ListAvailableVehicles(a.ctx)
	if err != nil {
		return err
	}
	fmt.Fprintln(a.out, "Vehículos disponibles en este momento:")
	a.printVehicles(vehicles)
	fmt.Fprintln(a.out, "El sistema rechazará traslapes de 60 min, recursos no disponibles o capacidad insuficiente.")

	tripID, err := a.id("ID del viaje a asignar")
	if err != nil {
		return err
	}
	driverID, err := a.id("ID del conductor")
	if err != nil {
		return err
	}
	vehicleID, err := a.id("ID del vehículo")
	if err != nil {
		return err
	}
	ok, err := a.confirm("¿Confirmar asignación?", true)
	if err != nil {
		return err
	}
	if !ok {
		return nil
	}
	if err := a.store.AssignTrip(a.ctx, tripID, driverID, vehicleID); err != nil {
		return err
	}
	fmt.Fprintln(a.out, "Viaje asignado. La disponibilidad operativa se ocupa al iniciar el viaje.")
	t, err := a.store.GetTrip(a.ctx, tripID)
	if err != nil {
		return err
	}
	a.printTripDetail(t)
	return nil
}

func (a *App) startTrip() error {
	rows, err := a.store.ListTrips(a.ctx, store.TripFilter{Estado: "ASIGNADO"})
	if err != nil {
		return err
	}
	a.printTrips(rows)
	if len(rows) == 0 {
		return errors.New("no hay viajes asignados pendientes de iniciar")
	}
	id, err := a.id("ID del viaje a iniciar")
	if err != nil {
		return err
	}
	ok, err := a.confirm("¿Pasar el viaje a EN CURSO?", true)
	if err != nil {
		return err
	}
	if !ok {
		return nil
	}
	if err := a.store.UpdateTripState(a.ctx, id, "EN_CURSO"); err != nil {
		return err
	}
	fmt.Fprintln(a.out, "Viaje EN CURSO. Conductor y vehículo marcados como no disponibles por trigger.")
	t, err := a.store.GetTrip(a.ctx, id)
	if err != nil {
		return err
	}
	a.printTripDetail(t)
	return nil
}

func (a *App) completeTrip() error {
	rows, err := a.store.InProgressTrips(a.ctx)
	if err != nil {
		return err
	}
	a.printTrips(rows)
	if len(rows) == 0 {
		return errors.New("no hay viajes en curso")
	}
	id, err := a.id("ID del viaje a completar")
	if err != nil {
		return err
	}
	ok, err := a.confirm("¿Marcar el viaje como COMPLETADO? El cobro queda pendiente si no hay pago.", true)
	if err != nil {
		return err
	}
	if !ok {
		return nil
	}
	if err := a.store.UpdateTripState(a.ctx, id, "COMPLETADO"); err != nil {
		return err
	}
	fmt.Fprintln(a.out, "Viaje COMPLETADO. Puede registrar el pago en el menú Pagos.")
	t, err := a.store.GetTrip(a.ctx, id)
	if err != nil {
		return err
	}
	a.printTripDetail(t)
	return nil
}

func (a *App) cancelTrip() error {
	id, err := a.id("ID del viaje a cancelar")
	if err != nil {
		return err
	}
	t, err := a.store.GetTrip(a.ctx, id)
	if err != nil {
		return err
	}
	a.printTripDetail(t)
	if t.Estado == "CANCELADO" || t.Estado == "COMPLETADO" {
		return fmt.Errorf("el viaje ya está en estado %s", t.Estado)
	}
	ok, err := a.confirm("¿Cancelar definitivamente este viaje? Un viaje cancelado no genera cobro.", false)
	if err != nil {
		return err
	}
	if !ok {
		return nil
	}
	if err := a.store.UpdateTripState(a.ctx, id, "CANCELADO"); err != nil {
		return err
	}
	fmt.Fprintln(a.out, "Viaje CANCELADO.")
	t, err = a.store.GetTrip(a.ctx, id)
	if err != nil {
		return err
	}
	a.printTripDetail(t)
	return nil
}

func (a *App) editTrip() error {
	rows, err := a.store.ListTrips(a.ctx, store.TripFilter{Estado: "SOLICITADO"})
	if err != nil {
		return err
	}
	a.printTrips(rows)
	if len(rows) == 0 {
		return errors.New("no hay solicitudes editables en estado SOLICITADO")
	}
	id, err := a.id("ID de la solicitud a editar")
	if err != nil {
		return err
	}
	t, err := a.store.GetTrip(a.ctx, id)
	if err != nil {
		return err
	}
	if t.Estado != "SOLICITADO" {
		return errors.New("solo se puede editar una solicitud en estado SOLICITADO")
	}
	in := store.TripInput{
		IDCliente:       t.IDCliente,
		Telefono:        t.TelefonoContacto,
		Origen:          t.Origen,
		Destino:         t.Destino,
		Modalidad:       t.Modalidad,
		FechaSolicitada: t.FechaSolicitada,
		Pasajeros:       t.Pasajeros,
		IDTarifa:        t.IDTarifa,
		TarifaAcordada:  t.Tarifa,
	}

	telRaw, err := a.textDefault("Teléfono de contacto", in.Telefono)
	if err != nil {
		return err
	}
	in.Telefono, err = validation.ValidatePhone(telRaw)
	if err != nil {
		return err
	}
	orig, err := a.textDefault("Origen", in.Origen)
	if err != nil {
		return err
	}
	in.Origen, err = validation.MaxLen("el origen", orig, 200)
	if err != nil {
		return err
	}
	dest, err := a.textDefault("Destino", in.Destino)
	if err != nil {
		return err
	}
	in.Destino, err = validation.MaxLen("el destino", dest, 200)
	if err != nil {
		return err
	}
	in.Pasajeros, err = a.integer("Pasajeros (1-8)", in.Pasajeros)
	if err != nil {
		return err
	}
	if in.Pasajeros < 1 || in.Pasajeros > 8 {
		return errors.New("los pasajeros deben ser entre 1 y 8")
	}

	fmt.Fprintf(a.out, "Modalidad actual: %s\n", in.Modalidad)
	fmt.Fprintln(a.out, "  1) INMEDIATO")
	fmt.Fprintln(a.out, "  2) PROGRAMADO")
	modo, err := a.readLine("Opción (Enter conserva, 1 o 2): ")
	if err != nil {
		return err
	}
	switch modo {
	case "":
	case "1":
		in.Modalidad = "INMEDIATO"
		in.FechaSolicitada = time.Now()
	case "2":
		in.Modalidad = "PROGRAMADO"
		newDate, derr := a.dateTime(
			"Fecha y hora solicitada ["+fmtTime(in.FechaSolicitada)+"] (Enter conserva)", true)
		if derr != nil {
			return derr
		}
		if !newDate.IsZero() {
			in.FechaSolicitada = newDate
		}
		if !in.FechaSolicitada.After(time.Now()) {
			return errors.New("un viaje programado debe tener fecha y hora futuras")
		}
	default:
		return errors.New("modalidad inválida")
	}

	tariffs, err := a.store.ListTariffs(a.ctx, false)
	if err != nil {
		return err
	}
	a.printTariffs(tariffs)
	currentTariff := "0"
	if in.IDTarifa.Valid {
		currentTariff = fmt.Sprintf("%d", in.IDTarifa.Int64)
	}
	rawTariff, err := a.textDefault("Tarifa de referencia (ID, 0 = sin referencia)", currentTariff)
	if err != nil {
		return err
	}
	tariffID, err := validation.OptionalID(rawTariff)
	if err != nil {
		return err
	}
	if tariffID > 0 {
		tt, err := a.store.GetTariff(a.ctx, tariffID)
		if err != nil {
			return err
		}
		if tt.Activa == 0 {
			return errors.New("la tarifa de referencia está inactiva")
		}
		in.IDTarifa = sql.NullInt64{Int64: tariffID, Valid: true}
	} else {
		in.IDTarifa = sql.NullInt64{}
	}
	in.TarifaAcordada, err = a.amount("Importe acordado en MXN", in.TarifaAcordada, true)
	if err != nil {
		return err
	}

	ok, err := a.confirm("¿Guardar cambios de la solicitud?", true)
	if err != nil {
		return err
	}
	if !ok {
		return nil
	}
	if err := a.store.UpdateTrip(a.ctx, id, in); err != nil {
		return err
	}
	fmt.Fprintln(a.out, "Solicitud actualizada.")
	t, err = a.store.GetTrip(a.ctx, id)
	if err != nil {
		return err
	}
	a.printTripDetail(t)
	return nil
}

func (a *App) pendingTrips() error {
	rows, err := a.store.PendingTrips(a.ctx)
	if err != nil {
		return err
	}
	fmt.Fprintln(a.out, "Viajes pendientes de asignación (vista vw_viajes_pendientes_asignacion):")
	a.printTrips(rows)
	return nil
}
