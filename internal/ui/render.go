package ui

import (
	"database/sql"
	"fmt"
	"strings"
	"text/tabwriter"
	"time"

	"taxicentral/internal/store"
	"taxicentral/internal/validation"
)

func trunc(s string, n int) string {
	r := []rune(strings.TrimSpace(s))
	if len(r) <= n {
		return string(r)
	}
	if n <= 1 {
		return string(r[:n])
	}
	return string(r[:n-1]) + "…"
}

func money(v float64) string { return fmt.Sprintf("$%.2f", v) }

func yesNo(v int) string {
	if v == 1 {
		return "Sí"
	}
	return "No"
}

func nullStr(v sql.NullString) string {
	if !v.Valid || strings.TrimSpace(v.String) == "" {
		return "-"
	}
	return v.String
}

func nullTime(v sql.NullTime) string {
	if !v.Valid {
		return "-"
	}
	return validation.FormatDateTime(v.Time)
}

func fmtTime(t time.Time) string { return validation.FormatDateTime(t) }

func fmtDate(t time.Time) string { return validation.FormatDate(t) }

func (a *App) printClients(rows []store.ClientRow) {
	if len(rows) == 0 {
		fmt.Fprintln(a.out, "No hay clientes que coincidan.")
		return
	}
	w := tabwriter.NewWriter(a.out, 0, 4, 2, ' ', 0)
	fmt.Fprintln(w, "ID\tNOMBRE\tTELÉFONO\tDIRECCIÓN\tESTADO\tVIAJES\tÚLTIMO VIAJE\tMOTIVO BAJA")
	for _, c := range rows {
		estado := "Activo"
		if c.Activo == 0 {
			estado = "Retirado"
		}
		fmt.Fprintf(w, "%d\t%s\t%s\t%s\t%s\t%d\t%s\t%s\n",
			c.ID, trunc(c.Nombre, 28), c.Telefono, trunc(nullStr(c.Direccion), 28),
			estado, c.ViajesHistoricos, nullTime(c.UltimoViaje), trunc(nullStr(c.MotivoBaja), 30))
	}
	w.Flush()
}

func (a *App) printDrivers(rows []store.DriverRow) {
	if len(rows) == 0 {
		fmt.Fprintln(a.out, "No hay conductores que coincidan.")
		return
	}
	w := tabwriter.NewWriter(a.out, 0, 4, 2, ' ', 0)
	fmt.Fprintln(w, "ID\tNOMBRE\tTELÉFONO\tLICENCIA\tESTADO\tVIAJES\tPRÓX. ASIGNACIÓN\tMOTIVO BAJA")
	for _, d := range rows {
		fmt.Fprintf(w, "%d\t%s\t%s\t%s\t%s\t%d\t%s\t%s\n",
			d.ID, trunc(d.Nombre, 28), d.Telefono, d.Licencia, d.EstadoOperativo,
			d.ViajesHistoricos, nullTime(d.ProximoViaje), trunc(nullStr(d.MotivoBaja), 28))
	}
	w.Flush()
}

func (a *App) printVehicles(rows []store.VehicleRow) {
	if len(rows) == 0 {
		fmt.Fprintln(a.out, "No hay vehículos que coincidan.")
		return
	}
	w := tabwriter.NewWriter(a.out, 0, 4, 2, ' ', 0)
	fmt.Fprintln(w, "ID\tPLACA\tMARCA / MODELO\tCAP.\tESTADO\tVIAJES\tPRÓX. ASIGNACIÓN\tMOTIVO BAJA")
	for _, v := range rows {
		fmt.Fprintf(w, "%d\t%s\t%s\t%d\t%s\t%d\t%s\t%s\n",
			v.ID, v.Placa, trunc(v.Marca+" "+v.Modelo, 30), v.Capacidad,
			v.EstadoOperativo, v.ViajesHistoricos, nullTime(v.ProximoViaje), trunc(nullStr(v.MotivoBaja), 28))
	}
	w.Flush()
}

func (a *App) printTrips(rows []store.TripRow) {
	if len(rows) == 0 {
		fmt.Fprintln(a.out, "No hay viajes que coincidan.")
		return
	}
	w := tabwriter.NewWriter(a.out, 0, 3, 2, ' ', 0)
	fmt.Fprintln(w, "ID\tSOLICITADA\tCLIENTE\tORIGEN → DESTINO\tCONDUCTOR\tPLACA\tESTADO\tTARIFA\tCOBRO")
	for _, t := range rows {
		cliente := t.Cliente
		if cliente == "OCASIONAL" {
			cliente = "OCASIONAL " + t.TelefonoContacto
		}
		fmt.Fprintf(w, "%d\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\n",
			t.ID, fmtTime(t.FechaSolicitada), trunc(cliente, 24),
			trunc(t.Origen, 20)+" → "+trunc(t.Destino, 20),
			trunc(t.Conductor, 22), t.Placa, t.Estado, money(t.Tarifa), t.EstadoCobro)
	}
	w.Flush()
}

func (a *App) printTripDetail(t store.TripRow) {
	cliente := t.Cliente
	if t.IDCliente.Valid {
		cliente = fmt.Sprintf("%s (ID %d)", t.Cliente, t.IDCliente.Int64)
		if t.ClienteActivo.Valid && t.ClienteActivo.Int64 == 0 {
			cliente += " [cliente retirado]"
		}
	} else {
		cliente = "OCASIONAL (sin cuenta permanente)"
	}
	conductor := t.Conductor
	if t.IDConductor.Valid {
		conductor = fmt.Sprintf("%s (ID %d)", t.Conductor, t.IDConductor.Int64)
		if t.LicenciaConductor.Valid {
			conductor += " — licencia " + t.LicenciaConductor.String
		}
	}
	vehiculo := t.Vehiculo
	if t.IDVehiculo.Valid {
		vehiculo = fmt.Sprintf("%s — placa %s (ID %d, capacidad %d)",
			t.Vehiculo, t.Placa, t.IDVehiculo.Int64, t.CapacidadVehiculo.Int64)
	}
	ref := "sin referencia"
	if t.TarifaReferencia.Valid {
		ref = t.TarifaReferencia.String
	}

	fmt.Fprintf(a.out, "Viaje #%d — %s — Cobro: %s\n", t.ID, t.Estado, t.EstadoCobro)
	fmt.Fprintln(a.out, strings.Repeat("─", 72))
	fmt.Fprintf(a.out, "Cliente:            %s\n", cliente)
	fmt.Fprintf(a.out, "Teléfono contacto:  %s\n", t.TelefonoContacto)
	fmt.Fprintf(a.out, "Origen:             %s\n", t.Origen)
	fmt.Fprintf(a.out, "Destino:            %s\n", t.Destino)
	fmt.Fprintf(a.out, "Modalidad:          %s\n", t.Modalidad)
	fmt.Fprintf(a.out, "Solicitud:          %s\n", fmtTime(t.FechaSolicitud))
	fmt.Fprintf(a.out, "Hora solicitada:    %s\n", fmtTime(t.FechaSolicitada))
	fmt.Fprintf(a.out, "Fin estimado:       %s (ventana %d min)\n", fmtTime(t.FechaFinEstimada), t.DuracionMin)
	fmt.Fprintf(a.out, "Pasajeros:          %d\n", t.Pasajeros)
	fmt.Fprintf(a.out, "Conductor:          %s\n", conductor)
	fmt.Fprintf(a.out, "Vehículo:           %s\n", vehiculo)
	fmt.Fprintf(a.out, "Tarifa acordada:    %s (referencia: %s)\n", money(t.Tarifa), ref)
	fmt.Fprintf(a.out, "Inicio / fin:       %s / %s\n", nullTime(t.FechaInicio), nullTime(t.FechaFin))
	if t.IDPago.Valid {
		fmt.Fprintf(a.out, "Pago:               #%d %s — %s — %s\n",
			t.IDPago.Int64, money(t.ImportePagado.Float64), nullStr(t.MetodoPago), nullTime(t.FechaPago))
		fmt.Fprintf(a.out, "Total cobrado:      %s\n", money(t.TotalCobrado))
	} else {
		fmt.Fprintln(a.out, "Pago:               sin pago registrado")
		fmt.Fprintf(a.out, "Total cobrado:      %s\n", money(t.TotalCobrado))
	}
}

func (a *App) printPayments(rows []store.PaymentRow) {
	if len(rows) == 0 {
		fmt.Fprintln(a.out, "No hay pagos que coincidan.")
		return
	}
	w := tabwriter.NewWriter(a.out, 0, 3, 2, ' ', 0)
	fmt.Fprintln(w, "PAGO\tVIAJE\tFECHA\tIMPORTE\tMÉTODO\tCLIENTE\tCONDUCTOR\tPLACA\tDESTINO")
	for _, p := range rows {
		fmt.Fprintf(w, "%d\t%d\t%s\t%s\t%s\t%s\t%s\t%s\t%s\n",
			p.ID, p.IDViaje, fmtTime(p.FechaPago), money(p.Importe), p.Metodo,
			trunc(p.Cliente, 22), trunc(p.Conductor, 20), p.Placa, trunc(p.Destino, 24))
	}
	w.Flush()
}

func (a *App) printTariffs(rows []store.TariffRow) {
	if len(rows) == 0 {
		fmt.Fprintln(a.out, "No hay tarifas registradas.")
		return
	}
	w := tabwriter.NewWriter(a.out, 0, 4, 2, ' ', 0)
	fmt.Fprintln(w, "ID\tNOMBRE\tMONTO\tESTADO")
	for _, t := range rows {
		estado := "Activa"
		if t.Activa == 0 {
			estado = "Inactiva"
		}
		fmt.Fprintf(w, "%d\t%s\t%s\t%s\n", t.ID, t.Nombre, money(t.Monto), estado)
	}
	w.Flush()
}

func (a *App) printIncomeDays(rows []store.IncomeDay) {
	if len(rows) == 0 {
		fmt.Fprintln(a.out, "No hay pagos en el periodo.")
		return
	}
	w := tabwriter.NewWriter(a.out, 0, 4, 2, ' ', 0)
	fmt.Fprintln(w, "FECHA\tPAGOS\tTOTAL\tEFECTIVO\tTARJETA\tTRANSFERENCIA")
	for _, d := range rows {
		fmt.Fprintf(w, "%s\t%d\t%s\t%s\t%s\t%s\n",
			fmtDate(d.Fecha), d.NumPagos, money(d.Total), money(d.Efectivo),
			money(d.Tarjeta), money(d.Transferencia))
	}
	w.Flush()
}
