package gui

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"taxicentral/internal/store"
)

func (a *App) driversView() fyne.CanvasObject {
	query := ""
	includeInactive := false
	list := widget.NewList(
		func() int { return len(a.filteredDrivers(query, includeInactive)) },
		func() fyne.CanvasObject { return recordListTemplate() },
		func(id widget.ListItemID, obj fyne.CanvasObject) {
			rows := a.filteredDrivers(query, includeInactive)
			if id < 0 || id >= len(rows) {
				return
			}
			c := obj.(*fyne.Container)
			c.Objects = []fyne.CanvasObject{a.driverCard(rows[id])}
			c.Refresh()
		})
	list.HideSeparators = true
	search := widget.NewEntry()
	search.SetPlaceHolder("Buscar nombre, teléfono o licencia…")
	search.OnChanged = func(s string) {
		query = s
		list.Refresh()
	}
	inactive := widget.NewCheck("Incluir retirados", func(v bool) {
		includeInactive = v
		list.Refresh()
	})
	top := container.NewVBox(
		container.NewBorder(nil, nil, widget.NewLabel("Conductores"), inactive, search),
	)
	if a.canWrite() {
		top.Add(container.NewHBox(newActionButton("Nuevo conductor", widget.HighImportance, func() { a.driverForm(nil) })))
	}
	return container.NewBorder(top, nil, nil, nil, list)
}

func (a *App) filteredDrivers(query string, includeInactive bool) []store.DriverRow {
	var out []store.DriverRow
	for _, d := range a.drivers {
		if !includeInactive && d.Activo == 0 {
			continue
		}
		if query != "" && !fold(d.Nombre+" "+d.Telefono+" "+d.Licencia, query) {
			continue
		}
		out = append(out, d)
	}
	return out
}

func (a *App) driverCard(d store.DriverRow) fyne.CanvasObject {
	estado := d.EstadoOperativo
	if d.Activo == 0 {
		estado = "Retirado"
	}
	var actions []fyne.CanvasObject
	if a.canWrite() {
		actions = append(actions, newActionButton("Editar", widget.MediumImportance, func() { a.driverForm(&d) }))
		if d.Activo == 1 {
			label := "No disponible"
			if d.Disponible == 0 {
				label = "Disponible"
			}
			actions = append(actions, newActionButton(label, widget.MediumImportance, func() {
				a.runAction("Disponibilidad actualizada", func() error {
					return a.backend.SetDriverAvailability(a.ctx(), d.ID, d.Disponible == 0)
				})
			}))
			actions = append(actions, newActionButton("Retirar", widget.DangerImportance, func() {
				a.retireDialog("conductor", d.ID, d.Nombre)
			}))
		} else {
			actions = append(actions, newActionButton("Reactivar", widget.SuccessImportance, func() {
				a.runAction("Conductor reactivado", func() error { return a.backend.ReactivateDriver(a.ctx(), d.ID) })
			}))
		}
	}
	actions = append(actions, newActionButton("Historial", widget.MediumImportance, func() {
		trips, err := a.backend.TripsByDriver(a.ctx(), d.ID)
		if err != nil {
			a.showError(err)
			return
		}
		a.showTripsDialog(fmt.Sprintf("Historial de %s", d.Nombre), trips)
	}))
	return recordCard(fmt.Sprintf("#%d · %s", d.ID, d.Nombre),
		fmt.Sprintf("%s · %s · %s", d.Telefono, d.Licencia, estado),
		[]string{fmt.Sprintf("%d viajes · próxima: %s", d.ViajesHistoricos, nullTime(d.ProximoViaje))}, actions...)
}
