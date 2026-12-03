package gui

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"taxicentral/internal/store"
)

func (a *App) boardView() fyne.CanvasObject {
	a.resetTripCards()
	trips := a.filteredTrips()
	title := widget.NewLabel("Despacho en tiempo real")
	title.TextStyle.Bold = true
	title.SizeName = themeSizeHeading()

	stats := container.NewGridWithColumns(4,
		statCard("Por asignar", fmt.Sprint(a.overview.PendientesAsignacion), "Solicitudes", EstadoColor("SOLICITADO")),
		statCard("En curso", fmt.Sprint(a.overview.EnCurso), "Servicios activos", EstadoColor("EN_CURSO")),
		statCard("Por cobrar", fmt.Sprint(a.overview.PendientesCobro), "Completados sin pago", CobroColor("PENDIENTE DE COBRO")),
		statCard("Ingresos hoy", money(a.overview.IngresosHoy), "MXN · función almacenada", accentColor(a.accent)),
	)

	columns := container.NewHBox(
		a.boardColumn("SOLICITADO", trips),
		a.boardColumn("ASIGNADO", trips),
		a.boardColumn("EN_CURSO", trips),
		a.boardColumn("PENDIENTE DE COBRO", trips),
	)
	board := container.NewHScroll(columns)

	return container.NewBorder(
		container.NewVBox(container.NewPadded(title), stats,
			container.NewPadded(a.searchEntry)),
		nil, nil, nil, board)
}

func themeSizeHeading() fyne.ThemeSizeName { return "headingText" }

func (a *App) boardColumn(estado string, all []store.TripRow) fyne.CanvasObject {
	var rows []store.TripRow
	for _, t := range all {
		if estado == "PENDIENTE DE COBRO" {
			if t.Estado != "COMPLETADO" || t.IDPago.Valid || t.Pagado == 1 {
				continue
			}
		} else if t.Estado != estado {
			continue
		}
		rows = append(rows, t)
	}

	color := EstadoColor(estado)
	if estado == "PENDIENTE DE COBRO" {
		color = CobroColor(estado)
	}
	header := newPill(fmt.Sprintf("%s · %d", estado, len(rows)), color)

	cards := make([]*tripCardView, len(rows))
	for i, t := range rows {
		cards[i] = newTripCard(t, a)
	}
	a.appendTripCards(cards)

	list := widget.NewList(
		func() int { return len(cards) },
		func() fyne.CanvasObject { return tripListTemplate(a) },
		func(id widget.ListItemID, obj fyne.CanvasObject) {
			if id < 0 || id >= len(cards) {
				return
			}
			c := obj.(*fyne.Container)
			c.Objects = []fyne.CanvasObject{cards[id].root}
			c.Refresh()
		},
	)
	list.HideSeparators = true
	if len(cards) == 0 {
		return container.New(fixedWidthLayout{width: 310}, container.NewVBox(header,
			newEmptyState("Sin viajes en esta etapa")))
	}
	return container.New(fixedWidthLayout{width: 310}, container.NewVBox(header, list))
}

func (a *App) appendTripCards(cards []*tripCardView) {
	a.cardsMu.Lock()
	a.cards = append(a.cards, cards...)
	a.cardsMu.Unlock()
}

func (a *App) resetTripCards() { a.setTripCards(nil) }
