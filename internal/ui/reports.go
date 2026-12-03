package ui

import (
	"errors"
	"fmt"
	"text/tabwriter"
)

func (a *App) menuReports() error {
	for {
		fmt.Fprintln(a.out, "--- CONSULTAS E INFORMES ---")
		fmt.Fprintln(a.out, "  1) Viajes pendientes de asignación")
		fmt.Fprintln(a.out, "  2) Viajes en curso")
		fmt.Fprintln(a.out, "  3) Viajes completados pendientes de cobro")
		fmt.Fprintln(a.out, "  4) Ingresos por día")
		fmt.Fprintln(a.out, "  5) Ingresos por intervalo de fechas")
		fmt.Fprintln(a.out, "  6) Viajes e ingresos por conductor en un periodo")
		fmt.Fprintln(a.out, "  7) Resumen general")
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
			actionErr = a.reportPending()
		case "2":
			actionErr = a.reportInProgress()
		case "3":
			actionErr = a.reportUnpaid()
		case "4":
			actionErr = a.reportIncomeDay()
		case "5":
			actionErr = a.reportIncomePeriod()
		case "6":
			actionErr = a.reportDriverPerformance()
		case "7":
			actionErr = a.reportOverview()
		default:
			fmt.Fprintf(a.out, "Opción no válida: %q\n", op)
		}
		if actionErr != nil && a.handleAction(actionErr) {
			return ErrEOF
		}
		fmt.Fprintln(a.out)
	}
}

func (a *App) reportPending() error {
	rows, err := a.store.PendingTrips(a.ctx)
	if err != nil {
		return err
	}
	fmt.Fprintln(a.out, "Viajes pendientes de asignación (vw_viajes_pendientes_asignacion):")
	a.printTrips(rows)
	return nil
}

func (a *App) reportInProgress() error {
	rows, err := a.store.InProgressTrips(a.ctx)
	if err != nil {
		return err
	}
	fmt.Fprintln(a.out, "Viajes en curso (vw_viajes_en_curso):")
	a.printTrips(rows)
	return nil
}

func (a *App) reportUnpaid() error {
	rows, err := a.store.UnpaidTrips(a.ctx)
	if err != nil {
		return err
	}
	fmt.Fprintln(a.out, "Viajes completados pendientes de cobro (vw_viajes_pendientes_cobro):")
	a.printTrips(rows)
	return nil
}

func (a *App) reportIncomeDay() error {
	day, err := a.date("Fecha a consultar (AAAA-MM-DD)", false)
	if err != nil {
		return err
	}
	total, err := a.store.IncomeForPeriod(a.ctx, day, day)
	if err != nil {
		return err
	}
	days, err := a.store.DailyIncome(a.ctx, day, day)
	if err != nil {
		return err
	}
	fmt.Fprintf(a.out, "Ingresos de %s según fn_ingresos_periodo: %s\n", fmtDate(day), money(total))
	rows, err := a.store.ListPayments(a.ctx, day, day)
	if err != nil {
		return err
	}
	if len(rows) > 0 {
		fmt.Fprintln(a.out, "Pagos del día:")
		a.printPayments(rows)
	}
	a.printIncomeDays(days)
	return nil
}

func (a *App) reportIncomePeriod() error {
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
	total, err := a.store.IncomeForPeriod(a.ctx, desde, hasta)
	if err != nil {
		return err
	}
	days, err := a.store.DailyIncome(a.ctx, desde, hasta)
	if err != nil {
		return err
	}
	fmt.Fprintf(a.out, "Ingresos del %s al %s según fn_ingresos_periodo: %s\n",
		fmtDate(desde), fmtDate(hasta), money(total))
	fmt.Fprintln(a.out, "Desglose diario (vw_ingresos_por_dia):")
	a.printIncomeDays(days)
	if len(days) == 0 {
		fmt.Fprintln(a.out, "El total es 0.00 porque no hay pagos en el periodo.")
	}
	return nil
}

func (a *App) reportDriverPerformance() error {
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
	rows, err := a.store.DriverPerformance(a.ctx, desde, hasta)
	if err != nil {
		return err
	}
	fmt.Fprintf(a.out, "Desempeño por conductor del %s al %s (vw_viajes_conductores + funciones)\n",
		fmtDate(desde), fmtDate(hasta))
	if len(rows) == 0 {
		fmt.Fprintln(a.out, "No hay viajes completados en el periodo.")
		return nil
	}
	w := tabwriter.NewWriter(a.out, 0, 4, 2, ' ', 0)
	fmt.Fprintln(w, "ID\tCONDUCTOR\tVIAJES (VISTA)\tVIAJES (FUNCIÓN)\tFACTURADO\tCOBRADO (FUNCIÓN)\tPENDIENTE")
	for _, p := range rows {
		fmt.Fprintf(w, "%d\t%s\t%d\t%d\t%s\t%s\t%s\n",
			p.ID, p.Nombre, p.Viajes, p.ViajesFuncion, money(p.Facturado),
			money(p.Cobrado), money(p.Pendiente))
	}
	w.Flush()
	return nil
}

func (a *App) reportOverview() error {
	o, err := a.store.GetOverview(a.ctx)
	if err != nil {
		return err
	}
	fmt.Fprintln(a.out, "Resumen general (vistas y función de ingresos):")
	fmt.Fprintf(a.out, "  Clientes activos:                 %d\n", o.ClientesActivos)
	fmt.Fprintf(a.out, "  Conductores activos:              %d\n", o.ConductoresActivos)
	fmt.Fprintf(a.out, "  Vehículos activos:                %d\n", o.VehiculosActivos)
	fmt.Fprintf(a.out, "  Viajes pendientes de asignación:  %d\n", o.PendientesAsignacion)
	fmt.Fprintf(a.out, "  Viajes en curso:                  %d\n", o.EnCurso)
	fmt.Fprintf(a.out, "  Viajes completados sin cobro:     %d\n", o.PendientesCobro)
	fmt.Fprintf(a.out, "  Ingresos de hoy:                  %s\n", money(o.IngresosHoy))
	return nil
}
