package gui

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"taxicentral/internal/store"
)

func (a *App) paymentsView() fyne.CanvasObject {
	var pending []store.TripRow
	for _, t := range a.trips {
		if t.Estado == "COMPLETADO" && !t.IDPago.Valid && t.Pagado == 0 {
			pending = append(pending, t)
		}
	}
	pendingList := widget.NewList(func() int { return len(pending) },
		func() fyne.CanvasObject { return recordListTemplate() },
		func(id widget.ListItemID, obj fyne.CanvasObject) {
			if id < 0 || id >= len(pending) {
				return
			}
			c := obj.(*fyne.Container)
			t := pending[id]
			var actions []fyne.CanvasObject
			if a.canWrite() {
				actions = append(actions, newActionButton("Cobrar", widget.HighImportance, func() { a.openPaymentDialog(t) }))
			}
			actions = append(actions, newActionButton("Detalle", widget.MediumImportance, func() { a.showTripDetail(t) }))
			c.Objects = []fyne.CanvasObject{recordCard(
				fmt.Sprintf("Viaje #%d · %s", t.ID, t.Cliente),
				fmt.Sprintf("%s · %s", t.Conductor, t.Placa),
				[]string{fmt.Sprintf("Tarifa %s · %s", money(t.Tarifa), t.EstadoCobro)}, actions...)}
			c.Refresh()
		})
	pendingList.HideSeparators = true

	history := widget.NewList(func() int { return len(a.payments) },
		func() fyne.CanvasObject { return recordListTemplate() },
		func(id widget.ListItemID, obj fyne.CanvasObject) {
			if id < 0 || id >= len(a.payments) {
				return
			}
			p := a.payments[id]
			c := obj.(*fyne.Container)
			c.Objects = []fyne.CanvasObject{recordCard(
				fmt.Sprintf("Pago #%d · viaje #%d · %s", p.ID, p.IDViaje, money(p.Importe)),
				fmt.Sprintf("%s · %s", p.Metodo, fmtDateTime(p.FechaPago)),
				[]string{fmt.Sprintf("%s · %s · %s", p.Cliente, p.Conductor, p.Placa)},
				newActionButton("Detalle del viaje", widget.MediumImportance, func() {
					t, err := a.backend.GetTrip(a.ctx(), p.IDViaje)
					if err != nil {
						a.showError(err)
						return
					}
					a.showTripDetail(t)
				}))}
			c.Refresh()
		})
	history.HideSeparators = true

	left := container.NewVBox(widget.NewLabel("Pendientes de cobro"), pendingList)
	right := container.NewVBox(widget.NewLabel("Pagos registrados"), history)
	if len(pending) == 0 {
		left.Add(newEmptyState("No hay viajes completados pendientes de cobro."))
	}
	if len(a.payments) == 0 {
		right.Add(newEmptyState("No hay pagos registrados."))
	}
	return container.NewVSplit(left, right)
}
