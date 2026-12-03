package store

import (
	"context"
	"time"

	"taxicentral/internal/mysqlx"
)

// IncomeForPeriod llama fn_ingresos_periodo (extremos inclusivos).
func (s *Store) IncomeForPeriod(ctx context.Context, desde, hasta time.Time) (float64, error) {
	var total float64
	err := s.DB.QueryRowContext(ctx,
		`SELECT fn_ingresos_periodo(?, ?)`,
		desde.Format("2006-01-02"), hasta.Format("2006-01-02")).Scan(&total)
	return total, mysqlx.Friendly(err)
}

// DailyIncome lee el desglose de vw_ingresos_por_dia para un periodo.
func (s *Store) DailyIncome(ctx context.Context, desde, hasta time.Time) ([]IncomeDay, error) {
	rows, err := s.DB.QueryContext(ctx,
		`SELECT fecha, num_pagos, total, efectivo, tarjeta, transferencia
		   FROM vw_ingresos_por_dia
		  WHERE fecha BETWEEN ? AND ?
		  ORDER BY fecha`,
		desde.Format("2006-01-02"), hasta.Format("2006-01-02"))
	if err != nil {
		return nil, mysqlx.Friendly(err)
	}
	defer rows.Close()
	var out []IncomeDay
	for rows.Next() {
		var d IncomeDay
		if err := rows.Scan(&d.Fecha, &d.NumPagos, &d.Total, &d.Efectivo, &d.Tarjeta, &d.Transferencia); err != nil {
			return nil, mysqlx.Friendly(err)
		}
		out = append(out, d)
	}
	return out, mysqlx.Friendly(rows.Err())
}

// DriverPerformance agrega viajes completados desde vw_viajes_conductores
// y usa las funciones almacenadas para comprobar viajes e ingresos.
func (s *Store) DriverPerformance(ctx context.Context, desde, hasta time.Time) ([]DriverPerformance, error) {
	rows, err := s.DB.QueryContext(ctx,
		`SELECT v.id_conductor, v.conductor, COUNT(*) AS viajes,
		        COALESCE(SUM(v.tarifa_acordada), 0) AS facturado,
		        COALESCE(SUM(CASE WHEN v.id_pago IS NULL THEN v.tarifa_acordada ELSE 0 END), 0) AS pendiente
		   FROM vw_viajes_conductores v
		  WHERE v.estado = 'COMPLETADO'
		    AND DATE(v.fecha_hora_fin) BETWEEN ? AND ?
		  GROUP BY v.id_conductor, v.conductor
		  ORDER BY v.conductor`,
		desde.Format("2006-01-02"), hasta.Format("2006-01-02"))
	if err != nil {
		return nil, mysqlx.Friendly(err)
	}
	defer rows.Close()
	var out []DriverPerformance
	for rows.Next() {
		var p DriverPerformance
		if err := rows.Scan(&p.ID, &p.Nombre, &p.Viajes, &p.Facturado, &p.Pendiente); err != nil {
			return nil, mysqlx.Friendly(err)
		}
		err := s.DB.QueryRowContext(ctx,
			`SELECT fn_viajes_completados_conductor(?, ?, ?),
			        fn_ingresos_conductor_periodo(?, ?, ?)`,
			p.ID, desde.Format("2006-01-02"), hasta.Format("2006-01-02"),
			p.ID, desde.Format("2006-01-02"), hasta.Format("2006-01-02")).
			Scan(&p.ViajesFuncion, &p.Cobrado)
		if err != nil {
			return nil, mysqlx.Friendly(err)
		}
		out = append(out, p)
	}
	return out, mysqlx.Friendly(rows.Err())
}

// DriverSummaryForPeriod llama directamente las funciones de conductor.
func (s *Store) DriverSummaryForPeriod(ctx context.Context, id int64, desde, hasta time.Time) (DriverFunctionSummary, error) {
	var out DriverFunctionSummary
	err := s.DB.QueryRowContext(ctx,
		`SELECT fn_viajes_completados_conductor(?, ?, ?),
		        fn_ingresos_conductor_periodo(?, ?, ?)`,
		id, desde.Format("2006-01-02"), hasta.Format("2006-01-02"),
		id, desde.Format("2006-01-02"), hasta.Format("2006-01-02")).
		Scan(&out.Viajes, &out.Ingresos)
	out.ConductorID = id
	return out, mysqlx.Friendly(err)
}

// GetOverview resume cifras desde vistas y la función de ingresos.
func (s *Store) GetOverview(ctx context.Context) (Overview, error) {
	var o Overview
	err := s.DB.QueryRowContext(ctx, `
		SELECT
		  (SELECT COUNT(*) FROM vw_clientes WHERE activo = 1),
		  (SELECT COUNT(*) FROM vw_conductores WHERE activo = 1),
		  (SELECT COUNT(*) FROM vw_vehiculos WHERE activo = 1),
		  (SELECT COUNT(*) FROM vw_viajes_pendientes_asignacion),
		  (SELECT COUNT(*) FROM vw_viajes_en_curso),
		  (SELECT COUNT(*) FROM vw_viajes_pendientes_cobro),
		  fn_ingresos_periodo(CURDATE(), CURDATE())`).
		Scan(&o.ClientesActivos, &o.ConductoresActivos, &o.VehiculosActivos,
			&o.PendientesAsignacion, &o.EnCurso, &o.PendientesCobro, &o.IngresosHoy)
	return o, mysqlx.Friendly(err)
}
