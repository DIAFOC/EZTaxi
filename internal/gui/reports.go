package gui

import (
	"fmt"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"taxicentral/internal/store"
	"taxicentral/internal/validation"
)

func (a *App) reportsView() fyne.CanvasObject {
	desde := widget.NewEntry()
	hasta := widget.NewEntry()
	desde.SetText(time.Now().AddDate(0, 0, -30).Format("2006-01-02"))
	hasta.SetText(time.Now().Format("2006-01-02"))
	incomeLabel := widget.NewLabel("Ingresos del periodo: —")
	incomeLabel.TextStyle.Bold = true
	daily := container.NewVBox()
	performance := container.NewVBox()

	compute := func() {
		d, err := validation.ParseDate(desde.Text)
		if err != nil {
			a.showError(err)
			return
		}
		h, err := validation.ParseDate(hasta.Text)
		if err != nil {
			a.showError(err)
			return
		}
		if h.Before(d) {
			a.showError(fmt.Errorf("la fecha final no puede ser anterior a la inicial"))
			return
		}
		a.loading.Show()
		go func() {
			total, err1 := a.backend.IncomeForPeriod(a.ctx(), d, h)
			days, err2 := a.backend.DailyIncome(a.ctx(), d, h)
			perf, err3 := a.backend.DriverPerformance(a.ctx(), d, h)
			fyne.Do(func() {
				a.loading.Hide()
				for _, err := range []error{err1, err2, err3} {
					if err != nil {
						a.showError(err)
						return
					}
				}
				incomeLabel.SetText(fmt.Sprintf("Ingresos del %s al %s: %s", fmtDate(d), fmtDate(h), money(total)))
				daily.Objects = reportDailyObjects(days)
				daily.Refresh()
				performance.Objects = reportPerformanceObjects(perf)
				performance.Refresh()
			})
		}()
	}

	top := container.NewVBox(
		container.NewHBox(widget.NewLabel("Desde"), desde, widget.NewLabel("Hasta"), hasta,
			newActionButton("Calcular", widget.HighImportance, compute)),
		incomeLabel,
	)
	quick := container.NewHBox(
		newActionButton("Pendientes de asignación", widget.MediumImportance, func() {
			a.showTripsDialog("Viajes pendientes de asignación", a.pendingTripsByState("SOLICITADO"))
		}),
		newActionButton("En curso", widget.MediumImportance, func() {
			a.showTripsDialog("Viajes en curso", a.pendingTripsByState("EN_CURSO"))
		}),
		newActionButton("Pendientes de cobro", widget.MediumImportance, func() {
			a.showTripsDialog("Viajes pendientes de cobro", a.unpaidTrips())
		}),
	)
	left := container.NewVBox(widget.NewLabel("Ingresos por día"), container.NewVScroll(daily))
	right := container.NewVBox(widget.NewLabel("Desempeño por conductor"), container.NewVScroll(performance))
	return container.NewBorder(container.NewVBox(top, quick), nil, nil, nil,
		container.NewVSplit(left, right))
}

func (a *App) pendingTripsByState(estado string) []store.TripRow {
	var out []store.TripRow
	for _, t := range a.trips {
		if t.Estado == estado {
			out = append(out, t)
		}
	}
	return out
}

func (a *App) unpaidTrips() []store.TripRow {
	var out []store.TripRow
	for _, t := range a.trips {
		if t.Estado == "COMPLETADO" && !t.IDPago.Valid && t.Pagado == 0 {
			out = append(out, t)
		}
	}
	return out
}

func reportDailyObjects(days []store.IncomeDay) []fyne.CanvasObject {
	if len(days) == 0 {
		return []fyne.CanvasObject{newEmptyState("No hay pagos en el periodo; la función devuelve 0.00.")}
	}
	out := make([]fyne.CanvasObject, 0, len(days))
	for _, d := range days {
		out = append(out, recordCard(fmtDate(d.Fecha),
			fmt.Sprintf("%d pagos · %s", d.NumPagos, money(d.Total)),
			[]string{fmt.Sprintf("Efectivo %s · Tarjeta %s · Transferencia %s",
				money(d.Efectivo), money(d.Tarjeta), money(d.Transferencia))}))
	}
	return out
}

func reportPerformanceObjects(rows []store.DriverPerformance) []fyne.CanvasObject {
	if len(rows) == 0 {
		return []fyne.CanvasObject{newEmptyState("No hay viajes completados en el periodo.")}
	}
	out := make([]fyne.CanvasObject, 0, len(rows))
	for _, p := range rows {
		out = append(out, recordCard(p.Nombre,
			fmt.Sprintf("%d viajes (vista) · %d viajes (función)", p.Viajes, p.ViajesFuncion),
			[]string{fmt.Sprintf("Facturado %s · cobrado %s · pendiente %s",
				money(p.Facturado), money(p.Cobrado), money(p.Pendiente))}))
	}
	return out
}
