package gui

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"

	"taxicentral/internal/store"
	"taxicentral/internal/validation"
)

func (a *App) openNewTripDialog() {
	if !a.canWrite() {
		a.showInfo("Solo consulta", "La cuenta configurada no tiene permisos de escritura.")
		return
	}
	ctx := context.Background()
	clients, err := a.backend.ListClients(ctx, "", false)
	if err != nil {
		a.showError(err)
		return
	}
	tariffs, err := a.backend.ListTariffs(ctx, false)
	if err != nil {
		a.showError(err)
		return
	}

	clientOptions := []string{"Ocasional (sin cuenta permanente)"}
	for _, c := range clients {
		clientOptions = append(clientOptions, fmt.Sprintf("%d · %s · %s", c.ID, c.Nombre, c.Telefono))
	}
	clientSelect := widget.NewSelect(clientOptions, nil)
	clientSelect.SetSelectedIndex(0)
	phone := widget.NewEntry()
	phone.SetPlaceHolder("Teléfono de contacto (7–15 dígitos)")
	clientSelect.OnChanged = func(string) {
		idx := clientSelect.SelectedIndex()
		if idx > 0 && idx <= len(clients) {
			phone.SetText(clients[idx-1].Telefono)
		} else if idx == 0 {
			phone.SetText("")
		}
	}

	origin := widget.NewEntry()
	origin.SetPlaceHolder("Origen del viaje")
	destination := widget.NewEntry()
	destination.SetPlaceHolder("Destino del viaje")
	passengerOptions := []string{"1", "2", "3", "4", "5", "6", "7", "8"}
	passengers := widget.NewSelect(passengerOptions, nil)
	passengers.SetSelectedIndex(0)

	modality := widget.NewRadioGroup([]string{"Inmediato", "Programado"}, nil)
	modality.SetSelected("Inmediato")
	scheduled := widget.NewEntry()
	scheduled.SetPlaceHolder("Fecha y hora programada: AAAA-MM-DD HH:MM")
	scheduled.Hide()
	modality.OnChanged = func(value string) {
		if value == "Programado" {
			scheduled.Show()
		} else {
			scheduled.Hide()
		}
	}

	tariffOptions := []string{"Sin referencia · importe manual"}
	for _, t := range tariffs {
		tariffOptions = append(tariffOptions, fmt.Sprintf("%d · %s · %s", t.ID, t.Nombre, money(t.Monto)))
	}
	tariffSelect := widget.NewSelect(tariffOptions, nil)
	tariffSelect.SetSelectedIndex(0)
	amount := widget.NewEntry()
	amount.SetPlaceHolder("Importe acordado MXN")
	tariffSelect.OnChanged = func(string) {
		idx := tariffSelect.SelectedIndex()
		if idx > 0 && idx <= len(tariffs) {
			amount.SetText(fmt.Sprintf("%.2f", tariffs[idx-1].Monto))
		}
	}

	items := []*widget.FormItem{
		widget.NewFormItem("Cliente", clientSelect),
		widget.NewFormItem("Contacto", phone),
		widget.NewFormItem("Origen", origin),
		widget.NewFormItem("Destino", destination),
		widget.NewFormItem("Pasajeros", passengers),
		widget.NewFormItem("Modalidad", modality),
		widget.NewFormItem("Programado para", scheduled),
		widget.NewFormItem("Tarifa de referencia", tariffSelect),
		widget.NewFormItem("Importe acordado", amount),
	}

	dialog.ShowForm("Nueva solicitud de viaje", "Registrar", "Cancelar", items, func(ok bool) {
		if !ok {
			return
		}
		in, err := buildTripInput(clientSelect.SelectedIndex(), clients, phone.Text,
			origin.Text, destination.Text, passengers.SelectedIndex()+1,
			modality.Selected, scheduled.Text, tariffSelect.SelectedIndex(), tariffs, amount.Text)
		if err != nil {
			a.showError(err)
			return
		}
		var id int64
		a.runAction("", func() error {
			var err error
			id, err = a.backend.CreateTrip(context.Background(), in)
			return err
		})
		// El estado final se muestra al refrescar; el ID queda disponible en el log.
		_ = id
	}, a.window)
}

func buildTripInput(clientIndex int, clients []store.ClientRow, phone, origin, dest string,
	passengers int, modality, scheduled string, tariffIndex int, tariffs []store.TariffRow,
	amountText string) (store.TripInput, error) {
	var in store.TripInput
	if clientIndex > 0 {
		if clientIndex > len(clients) {
			return in, fmt.Errorf("seleccione un cliente válido")
		}
		in.IDCliente = sql.NullInt64{Int64: clients[clientIndex-1].ID, Valid: true}
	}
	tel, err := validation.ValidatePhone(phone)
	if err != nil {
		return in, err
	}
	in.Telefono = tel
	in.Origen, err = validation.RequiredText("el origen", origin)
	if err != nil {
		return in, err
	}
	in.Destino, err = validation.RequiredText("el destino", dest)
	if err != nil {
		return in, err
	}
	if passengers < 1 || passengers > 8 {
		return in, fmt.Errorf("los pasajeros deben estar entre 1 y 8")
	}
	in.Pasajeros = passengers
	if modality == "Programado" {
		in.Modalidad = "PROGRAMADO"
		in.FechaSolicitada, err = validation.ParseDateTime(scheduled)
		if err != nil {
			return in, err
		}
		if !in.FechaSolicitada.After(time.Now()) {
			return in, fmt.Errorf("un viaje programado debe tener fecha y hora futuras")
		}
	} else {
		in.Modalidad = "INMEDIATO"
		in.FechaSolicitada = time.Now()
	}
	if tariffIndex > 0 {
		if tariffIndex > len(tariffs) {
			return in, fmt.Errorf("seleccione una tarifa válida")
		}
		in.IDTarifa = sql.NullInt64{Int64: tariffs[tariffIndex-1].ID, Valid: true}
	}
	in.TarifaAcordada, err = validation.ParseAmount(amountText)
	if err != nil {
		return in, err
	}
	return in, nil
}

func (a *App) openAssignDialog(t store.TripRow) {
	if !a.canWrite() {
		a.showInfo("Solo consulta", "La cuenta configurada no tiene permisos de escritura.")
		return
	}
	ctx := context.Background()
	drivers, err := a.backend.ListAvailableDrivers(ctx)
	if err != nil {
		a.showError(err)
		return
	}
	vehicles, err := a.backend.ListAvailableVehicles(ctx)
	if err != nil {
		a.showError(err)
		return
	}
	if len(drivers) == 0 || len(vehicles) == 0 {
		a.showInfo("Sin recursos disponibles", "No hay conductores o vehículos disponibles en este momento.")
		return
	}
	driverOptions := make([]string, len(drivers))
	for i, d := range drivers {
		driverOptions[i] = fmt.Sprintf("%d · %s", d.ID, d.Nombre)
	}
	vehicleOptions := make([]string, len(vehicles))
	for i, v := range vehicles {
		vehicleOptions[i] = fmt.Sprintf("%d · %s · %d pax", v.ID, v.Placa, v.Capacidad)
	}
	driverSelect := widget.NewSelect(driverOptions, nil)
	driverSelect.SetSelectedIndex(0)
	vehicleSelect := widget.NewSelect(vehicleOptions, nil)
	vehicleSelect.SetSelectedIndex(0)
	items := []*widget.FormItem{
		widget.NewFormItem("Conductor", driverSelect),
		widget.NewFormItem("Vehículo", vehicleSelect),
	}
	dialog.ShowForm(fmt.Sprintf("Asignar viaje #%d", t.ID), "Asignar", "Cancelar", items, func(ok bool) {
		if !ok {
			return
		}
		driverID := drivers[driverSelect.SelectedIndex()].ID
		vehicleID := vehicles[vehicleSelect.SelectedIndex()].ID
		a.runAction("Asignación registrada", func() error {
			return a.backend.AssignTrip(ctx, t.ID, driverID, vehicleID)
		})
	}, a.window)
}

func (a *App) confirmCancelTrip(t store.TripRow) {
	if !a.canWrite() {
		a.showInfo("Solo consulta", "La cuenta configurada no tiene permisos de escritura.")
		return
	}
	dialog.NewConfirm("Cancelar viaje",
		fmt.Sprintf("¿Cancelar el viaje #%d? Un viaje cancelado no genera cobro.", t.ID),
		func(ok bool) {
			if !ok {
				return
			}
			a.runAction("Viaje cancelado", func() error {
				return a.backend.UpdateTripState(context.Background(), t.ID, "CANCELADO")
			})
		}, a.window).Show()
}

func (a *App) transitionTrip(t store.TripRow, estado string) {
	if !a.canWrite() {
		a.showInfo("Solo consulta", "La cuenta configurada no tiene permisos de escritura.")
		return
	}
	action := "iniciar"
	if estado == "COMPLETADO" {
		action = "completar"
	}
	dialog.NewConfirm("Confirmar transición",
		fmt.Sprintf("¿Confirmas %s el viaje #%d?", action, t.ID), func(ok bool) {
			if !ok {
				return
			}
			a.runAction("Estado actualizado", func() error {
				return a.backend.UpdateTripState(context.Background(), t.ID, estado)
			})
		}, a.window).Show()
}

func (a *App) openPaymentDialog(t store.TripRow) {
	if !a.canWrite() {
		a.showInfo("Solo consulta", "La cuenta configurada no tiene permisos de escritura.")
		return
	}
	amount := widget.NewEntry()
	amount.SetText(fmt.Sprintf("%.2f", t.Tarifa))
	method := widget.NewSelect([]string{"EFECTIVO", "TARJETA", "TRANSFERENCIA"}, nil)
	method.SetSelectedIndex(0)
	items := []*widget.FormItem{
		widget.NewFormItem("Importe exacto", amount),
		widget.NewFormItem("Método", method),
	}
	dialog.ShowForm(fmt.Sprintf("Cobrar viaje #%d", t.ID), "Registrar pago", "Cancelar", items, func(ok bool) {
		if !ok {
			return
		}
		importe, err := validation.ParseAmount(amount.Text)
		if err != nil {
			a.showError(err)
			return
		}
		a.runAction("Pago registrado", func() error {
			return a.backend.RegisterPayment(context.Background(), t.ID, importe, method.Selected)
		})
	}, a.window)
}

func (a *App) showTripDetail(t store.TripRow) {
	progress := widget.NewProgressBar()
	p := EstimateTripProgress(t, time.Now())
	progress.SetValue(p.Value)
	fields := widget.NewForm(
		widget.NewFormItem("Cliente", widget.NewLabel(t.Cliente)),
		widget.NewFormItem("Contacto", widget.NewLabel(t.TelefonoContacto)),
		widget.NewFormItem("Origen", widget.NewLabel(t.Origen)),
		widget.NewFormItem("Destino", widget.NewLabel(t.Destino)),
		widget.NewFormItem("Modalidad", widget.NewLabel(t.Modalidad)),
		widget.NewFormItem("Solicitado", widget.NewLabel(fmtDateTime(t.FechaSolicitada))),
		widget.NewFormItem("Pasajeros", widget.NewLabel(fmt.Sprint(t.Pasajeros))),
		widget.NewFormItem("Conductor", widget.NewLabel(t.Conductor)),
		widget.NewFormItem("Vehículo", widget.NewLabel(t.Vehiculo+" · "+t.Placa)),
		widget.NewFormItem("Tarifa", widget.NewLabel(money(t.Tarifa))),
		widget.NewFormItem("Estado", widget.NewLabel(t.Estado)),
		widget.NewFormItem("Cobro", widget.NewLabel(t.EstadoCobro)),
		widget.NewFormItem("Inicio / fin", widget.NewLabel(fmt.Sprintf("%s / %s", nullTime(t.FechaInicio), nullTime(t.FechaFin)))),
	)
	content := container.NewVBox(
		widget.NewLabel(fmt.Sprintf("Viaje #%d", t.ID)),
		timelineRow(t), progress, newMutedLabel(p.Label), fields,
	)
	if t.IDPago.Valid {
		content.Add(widget.NewLabel(fmt.Sprintf("Pago #%d · %s · %s · %s",
			t.IDPago.Int64, money(t.ImportePagado.Float64), t.MetodoPago.String, nullTime(t.FechaPago))))
	}
	content.Add(newMutedLabel("ETA visual calculada con la ventana de 60 minutos; no es seguimiento GPS."))
	dialog.NewCustom("Detalle del viaje", "Cerrar", container.NewVScroll(content), a.window).Show()
}

func nullTime(t sql.NullTime) string {
	if !t.Valid {
		return "-"
	}
	return fmtDateTime(t.Time)
}

func nullStr(v sql.NullString) string {
	if !v.Valid || v.String == "" {
		return "-"
	}
	return v.String
}

func (a *App) showTripsDialog(title string, trips []store.TripRow) {
	if len(trips) == 0 {
		a.showInfo(title, "No hay viajes para mostrar.")
		return
	}
	cards := make([]*tripCardView, len(trips))
	for i, t := range trips {
		cards[i] = newTripCard(t, a)
	}
	list := widget.NewList(func() int { return len(cards) },
		func() fyne.CanvasObject { return tripListTemplate(a) },
		func(id widget.ListItemID, obj fyne.CanvasObject) {
			if id < 0 || id >= len(cards) {
				return
			}
			c := obj.(*fyne.Container)
			c.Objects = []fyne.CanvasObject{cards[id].root}
			c.Refresh()
		})
	list.HideSeparators = true
	dialog.NewCustom(title, "Cerrar", list, a.window).Show()
}
