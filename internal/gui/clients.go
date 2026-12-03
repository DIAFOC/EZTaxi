package gui

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"taxicentral/internal/store"
)

func (a *App) clientsView() fyne.CanvasObject {
	query := ""
	includeInactive := false
	list := widget.NewList(
		func() int { return len(a.filteredClients(query, includeInactive)) },
		func() fyne.CanvasObject { return recordListTemplate() },
		func(id widget.ListItemID, obj fyne.CanvasObject) {
			rows := a.filteredClients(query, includeInactive)
			if id < 0 || id >= len(rows) {
				return
			}
			c := obj.(*fyne.Container)
			c.Objects = []fyne.CanvasObject{a.clientCard(rows[id])}
			c.Refresh()
		})
	list.HideSeparators = true

	search := widget.NewEntry()
	search.SetPlaceHolder("Buscar nombre o teléfono…")
	search.OnChanged = func(s string) {
		query = s
		list.Refresh()
	}
	inactive := widget.NewCheck("Incluir retirados", func(v bool) {
		includeInactive = v
		list.Refresh()
	})
	top := container.NewVBox(
		container.NewBorder(nil, nil, widget.NewLabel("Clientes"), inactive, search),
	)
	if a.canWrite() {
		top.Add(container.NewHBox(newActionButton("Nuevo cliente", widget.HighImportance, func() { a.clientForm(nil) })))
	}
	return container.NewBorder(top, nil, nil, nil, list)
}

func (a *App) filteredClients(query string, includeInactive bool) []store.ClientRow {
	var out []store.ClientRow
	for _, c := range a.clients {
		if !includeInactive && c.Activo == 0 {
			continue
		}
		if query != "" && !containsFold(c.Nombre+" "+c.Telefono+" "+c.Direccion.String, query) {
			continue
		}
		out = append(out, c)
	}
	return out
}

func (a *App) clientCard(c store.ClientRow) fyne.CanvasObject {
	estado := "Activo"
	if c.Activo == 0 {
		estado = "Retirado"
	}
	var actions []fyne.CanvasObject
	if a.canWrite() {
		actions = append(actions, newActionButton("Editar", widget.MediumImportance, func() { a.clientForm(&c) }))
		if c.Activo == 1 {
			actions = append(actions, newActionButton("Retirar", widget.DangerImportance, func() {
				a.retireDialog("cliente", c.ID, c.Nombre)
			}))
		} else {
			actions = append(actions, newActionButton("Reactivar", widget.SuccessImportance, func() {
				a.runAction("Cliente reactivado", func() error { return a.backend.ReactivateClient(a.ctx(), c.ID) })
			}))
		}
	}
	actions = append(actions, newActionButton("Historial", widget.MediumImportance, func() {
		trips, err := a.backend.TripsByClient(a.ctx(), c.ID)
		if err != nil {
			a.showError(err)
			return
		}
		a.showTripsDialog(fmt.Sprintf("Historial de %s", c.Nombre), trips)
	}))
	return recordCard(fmt.Sprintf("#%d · %s", c.ID, c.Nombre),
		fmt.Sprintf("%s · %s", c.Telefono, estado),
		[]string{nullStr(c.Direccion), fmt.Sprintf("%d viajes · último: %s", c.ViajesHistoricos, nullTime(c.UltimoViaje))},
		actions...)
}

func containsFold(haystack, needle string) bool {
	return fold(haystack, needle)
}
