package gui

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"taxicentral/internal/store"
)

func (a *App) vehiclesView() fyne.CanvasObject {
	query := ""
	includeInactive := false
	list := widget.NewList(
		func() int { return len(a.filteredVehicles(query, includeInactive)) },
		func() fyne.CanvasObject { return recordListTemplate() },
		func(id widget.ListItemID, obj fyne.CanvasObject) {
			rows := a.filteredVehicles(query, includeInactive)
			if id < 0 || id >= len(rows) {
				return
			}
			c := obj.(*fyne.Container)
			c.Objects = []fyne.CanvasObject{a.vehicleCard(rows[id])}
			c.Refresh()
		})
	list.HideSeparators = true
	search := widget.NewEntry()
	search.SetPlaceHolder("Buscar placa, marca o modelo…")
	search.OnChanged = func(s string) {
		query = s
		list.Refresh()
	}
	inactive := widget.NewCheck("Incluir retirados", func(v bool) {
		includeInactive = v
		list.Refresh()
	})
	top := container.NewVBox(
		container.NewBorder(nil, nil, widget.NewLabel("Vehículos"), inactive, search),
	)
	if a.canWrite() {
		top.Add(container.NewHBox(newActionButton("Nuevo vehículo", widget.HighImportance, func() { a.vehicleForm(nil) })))
	}
	return container.NewBorder(top, nil, nil, nil, list)
}

func (a *App) filteredVehicles(query string, includeInactive bool) []store.VehicleRow {
	var out []store.VehicleRow
	for _, v := range a.vehicles {
		if !includeInactive && v.Activo == 0 {
			continue
		}
		if query != "" && !fold(v.Placa+" "+v.Marca+" "+v.Modelo, query) {
			continue
		}
		out = append(out, v)
	}
	return out
}

func (a *App) vehicleCard(v store.VehicleRow) fyne.CanvasObject {
	estado := v.EstadoOperativo
	if v.Activo == 0 {
		estado = "Retirado"
	}
	var actions []fyne.CanvasObject
	if a.canWrite() {
		actions = append(actions, newActionButton("Editar", widget.MediumImportance, func() { a.vehicleForm(&v) }))
		if v.Activo == 1 {
			label := "No disponible"
			if v.Disponible == 0 {
				label = "Disponible"
			}
			actions = append(actions, newActionButton(label, widget.MediumImportance, func() {
				a.runAction("Disponibilidad actualizada", func() error {
					return a.backend.SetVehicleAvailability(a.ctx(), v.ID, v.Disponible == 0)
				})
			}))
			actions = append(actions, newActionButton("Retirar", widget.DangerImportance, func() {
				a.retireDialog("vehículo", v.ID, v.Placa)
			}))
		} else {
			actions = append(actions, newActionButton("Reactivar", widget.SuccessImportance, func() {
				a.runAction("Vehículo reactivado", func() error { return a.backend.ReactivateVehicle(a.ctx(), v.ID) })
			}))
		}
	}
	actions = append(actions, newActionButton("Historial", widget.MediumImportance, func() {
		trips, err := a.backend.TripsByVehicle(a.ctx(), v.ID)
		if err != nil {
			a.showError(err)
			return
		}
		a.showTripsDialog(fmt.Sprintf("Historial de %s", v.Placa), trips)
	}))
	return recordCard(fmt.Sprintf("#%d · %s", v.ID, v.Placa),
		fmt.Sprintf("%s %s · %d pax · %s", v.Marca, v.Modelo, v.Capacidad, estado),
		[]string{fmt.Sprintf("%d viajes · próxima: %s", v.ViajesHistoricos, nullTime(v.ProximoViaje))}, actions...)
}
