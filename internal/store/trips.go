package store

import (
	"context"
	"database/sql"
	"strings"
	"time"

	"taxicentral/internal/mysqlx"
)

const tripColumns = `id_viaje, id_cliente, cliente, cliente_activo, telefono_contacto,
  origen, destino, modalidad, fecha_hora_solicitud, fecha_hora_solicitada,
  fecha_hora_fin_estimada, num_pasajeros, id_conductor, conductor,
  licencia_conductor, id_vehiculo, placa, vehiculo, capacidad_vehiculo,
  id_tarifa, tarifa_referencia, tarifa_acordada, duracion_estimada_min,
  estado, pagado, id_pago, importe_pagado, metodo_pago, fecha_pago,
  estado_cobro, total_cobrado, fecha_hora_inicio, fecha_hora_fin`

func scanTrip(sc interface{ Scan(...any) error }) (TripRow, error) {
	var t TripRow
	err := sc.Scan(
		&t.ID, &t.IDCliente, &t.Cliente, &t.ClienteActivo, &t.TelefonoContacto,
		&t.Origen, &t.Destino, &t.Modalidad, &t.FechaSolicitud, &t.FechaSolicitada,
		&t.FechaFinEstimada, &t.Pasajeros, &t.IDConductor, &t.Conductor,
		&t.LicenciaConductor, &t.IDVehiculo, &t.Placa, &t.Vehiculo, &t.CapacidadVehiculo,
		&t.IDTarifa, &t.TarifaReferencia, &t.Tarifa, &t.DuracionMin,
		&t.Estado, &t.Pagado, &t.IDPago, &t.ImportePagado, &t.MetodoPago, &t.FechaPago,
		&t.EstadoCobro, &t.TotalCobrado, &t.FechaInicio, &t.FechaFin,
	)
	return t, err
}

func (s *Store) queryTrips(ctx context.Context, query string, args ...any) ([]TripRow, error) {
	rows, err := s.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, mysqlx.Friendly(err)
	}
	defer rows.Close()
	var out []TripRow
	for rows.Next() {
		t, err := scanTrip(rows)
		if err != nil {
			return nil, mysqlx.Friendly(err)
		}
		out = append(out, t)
	}
	return out, mysqlx.Friendly(rows.Err())
}

// ListTrips busca viajes con filtros sobre vw_viajes_detalle.
func (s *Store) ListTrips(ctx context.Context, f TripFilter) ([]TripRow, error) {
	q := `SELECT ` + tripColumns + ` FROM vw_viajes_detalle`
	var conds []string
	var args []any
	if strings.TrimSpace(f.Estado) != "" {
		conds = append(conds, `estado = ?`)
		args = append(args, strings.ToUpper(strings.TrimSpace(f.Estado)))
	}
	if strings.TrimSpace(f.Texto) != "" {
		texto := strings.TrimSpace(f.Texto)
		digits := onlyDigits(texto)
		cond := `cliente LIKE CONCAT('%', ?, '%')`
		args = append(args, texto)
		if digits != "" {
			cond = `(` + cond + ` OR telefono_contacto LIKE CONCAT('%', ?, '%'))`
			args = append(args, digits)
		}
		conds = append(conds, cond)
	}
	if strings.TrimSpace(f.Conductor) != "" {
		conds = append(conds, `conductor LIKE CONCAT('%', ?, '%')`)
		args = append(args, strings.TrimSpace(f.Conductor))
	}
	if strings.TrimSpace(f.Placa) != "" {
		conds = append(conds, `placa LIKE CONCAT('%', ?, '%')`)
		args = append(args, normalizePlate(f.Placa))
	}
	if !f.Desde.IsZero() {
		conds = append(conds, `DATE(fecha_hora_solicitada) >= ?`)
		args = append(args, f.Desde.Format("2006-01-02"))
	}
	if !f.Hasta.IsZero() {
		conds = append(conds, `DATE(fecha_hora_solicitada) <= ?`)
		args = append(args, f.Hasta.Format("2006-01-02"))
	}
	if len(conds) > 0 {
		q += ` WHERE ` + strings.Join(conds, ` AND `)
	}
	q += ` ORDER BY fecha_hora_solicitud DESC, id_viaje DESC LIMIT 400`
	return s.queryTrips(ctx, q, args...)
}

// GetTrip obtiene el detalle de un viaje.
func (s *Store) GetTrip(ctx context.Context, id int64) (TripRow, error) {
	row := s.DB.QueryRowContext(ctx, `SELECT `+tripColumns+` FROM vw_viajes_detalle WHERE id_viaje = ?`, id)
	t, err := scanTrip(row)
	return t, mapNotFound(err)
}

// CreateTrip llama sp_viaje_crear.
func (s *Store) CreateTrip(ctx context.Context, in TripInput) (int64, error) {
	return s.callOutID(ctx,
		`CALL sp_viaje_crear(?, ?, ?, ?, ?, ?, ?, ?, ?, @taxi_nuevo_id)`,
		nullInt(in.IDCliente), in.Telefono, in.Origen, in.Destino, in.Modalidad,
		in.FechaSolicitada, in.Pasajeros, nullInt(in.IDTarifa), in.TarifaAcordada)
}

// UpdateTrip llama sp_viaje_actualizar (solo solicitudes no asignadas).
func (s *Store) UpdateTrip(ctx context.Context, id int64, in TripInput) error {
	return s.call(ctx,
		`CALL sp_viaje_actualizar(?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		id, in.Telefono, in.Origen, in.Destino, in.Modalidad,
		in.FechaSolicitada, in.Pasajeros, nullInt(in.IDTarifa), in.TarifaAcordada)
}

// AssignTrip llama sp_viaje_asignar.
func (s *Store) AssignTrip(ctx context.Context, id, idDriver, idVehicle int64) error {
	return s.call(ctx, `CALL sp_viaje_asignar(?, ?, ?)`, id, idDriver, idVehicle)
}

// UpdateTripState llama sp_viaje_actualizar_estado.
func (s *Store) UpdateTripState(ctx context.Context, id int64, estado string) error {
	return s.call(ctx, `CALL sp_viaje_actualizar_estado(?, ?)`, id, estado)
}

// RegisterPayment llama sp_pago_registrar.
func (s *Store) RegisterPayment(ctx context.Context, id int64, importe float64, metodo string) error {
	return s.call(ctx, `CALL sp_pago_registrar(?, ?, ?)`, id, importe, metodo)
}

// PendingTrips consulta vw_viajes_pendientes_asignacion.
func (s *Store) PendingTrips(ctx context.Context) ([]TripRow, error) {
	return s.queryTrips(ctx, `SELECT `+tripColumns+` FROM vw_viajes_pendientes_asignacion`)
}

// InProgressTrips consulta vw_viajes_en_curso.
func (s *Store) InProgressTrips(ctx context.Context) ([]TripRow, error) {
	return s.queryTrips(ctx, `SELECT `+tripColumns+` FROM vw_viajes_en_curso`)
}

// UnpaidTrips consulta vw_viajes_pendientes_cobro.
func (s *Store) UnpaidTrips(ctx context.Context) ([]TripRow, error) {
	return s.queryTrips(ctx, `SELECT `+tripColumns+` FROM vw_viajes_pendientes_cobro`)
}

// TripsByClient consulta el historial de un cliente.
func (s *Store) TripsByClient(ctx context.Context, id int64) ([]TripRow, error) {
	return s.queryTrips(ctx,
		`SELECT `+tripColumns+` FROM vw_viajes_detalle WHERE id_cliente = ? ORDER BY fecha_hora_solicitud DESC`, id)
}

// TripsByDriver consulta el historial de un conductor.
func (s *Store) TripsByDriver(ctx context.Context, id int64) ([]TripRow, error) {
	return s.queryTrips(ctx,
		`SELECT `+tripColumns+` FROM vw_viajes_detalle WHERE id_conductor = ? ORDER BY fecha_hora_solicitud DESC`, id)
}

// TripsByVehicle consulta el historial de un vehículo.
func (s *Store) TripsByVehicle(ctx context.Context, id int64) ([]TripRow, error) {
	return s.queryTrips(ctx,
		`SELECT `+tripColumns+` FROM vw_viajes_detalle WHERE id_vehiculo = ? ORDER BY fecha_hora_solicitud DESC`, id)
}

// ListPayments consulta vw_pagos_detalle, opcionalmente por fechas.
func (s *Store) ListPayments(ctx context.Context, desde, hasta time.Time) ([]PaymentRow, error) {
	q := `SELECT id_pago, id_viaje, importe, metodo, fecha_pago, estado_viaje,
	             cliente, telefono_contacto, origen, destino, conductor, placa, tarifa_acordada
	      FROM vw_pagos_detalle`
	var conds []string
	var args []any
	if !desde.IsZero() {
		conds = append(conds, `DATE(fecha_pago) >= ?`)
		args = append(args, desde.Format("2006-01-02"))
	}
	if !hasta.IsZero() {
		conds = append(conds, `DATE(fecha_pago) <= ?`)
		args = append(args, hasta.Format("2006-01-02"))
	}
	if len(conds) > 0 {
		q += ` WHERE ` + strings.Join(conds, ` AND `)
	}
	q += ` ORDER BY fecha_pago DESC, id_pago DESC LIMIT 500`
	rows, err := s.DB.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, mysqlx.Friendly(err)
	}
	defer rows.Close()
	var out []PaymentRow
	for rows.Next() {
		var p PaymentRow
		if err := rows.Scan(&p.ID, &p.IDViaje, &p.Importe, &p.Metodo, &p.FechaPago,
			&p.EstadoViaje, &p.Cliente, &p.Telefono, &p.Origen, &p.Destino,
			&p.Conductor, &p.Placa, &p.Tarifa); err != nil {
			return nil, mysqlx.Friendly(err)
		}
		out = append(out, p)
	}
	return out, mysqlx.Friendly(rows.Err())
}

func nullInt(v sql.NullInt64) any {
	if !v.Valid {
		return nil
	}
	return v.Int64
}
