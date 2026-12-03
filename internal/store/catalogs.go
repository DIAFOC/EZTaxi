package store

import (
	"context"
	"strings"

	"taxicentral/internal/mysqlx"
)

const clientColumns = `id_cliente, nombre, telefono, direccion, activo, motivo_baja,
  viajes_historicos, viajes_activos, ultimo_viaje`

func scanClient(sc interface{ Scan(...any) error }) (ClientRow, error) {
	var c ClientRow
	err := sc.Scan(&c.ID, &c.Nombre, &c.Telefono, &c.Direccion, &c.Activo,
		&c.MotivoBaja, &c.ViajesHistoricos, &c.ViajesActivos, &c.UltimoViaje)
	return c, err
}

// ListClients consulta vw_clientes con búsqueda por nombre o teléfono.
func (s *Store) ListClients(ctx context.Context, search string, includeInactive bool) ([]ClientRow, error) {
	q := `SELECT ` + clientColumns + ` FROM vw_clientes`
	var conds []string
	var args []any
	search = strings.TrimSpace(search)
	if search != "" {
		digits := onlyDigits(search)
		cond := `nombre LIKE CONCAT('%', ?, '%')`
		args = append(args, search)
		if digits != "" {
			cond = `(` + cond + ` OR telefono LIKE CONCAT('%', ?, '%'))`
			args = append(args, digits)
		}
		conds = append(conds, cond)
	}
	if !includeInactive {
		conds = append(conds, `activo = 1`)
	}
	if len(conds) > 0 {
		q += ` WHERE ` + strings.Join(conds, ` AND `)
	}
	q += ` ORDER BY activo DESC, nombre`
	rows, err := s.DB.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, mysqlx.Friendly(err)
	}
	defer rows.Close()
	var out []ClientRow
	for rows.Next() {
		c, err := scanClient(rows)
		if err != nil {
			return nil, mysqlx.Friendly(err)
		}
		out = append(out, c)
	}
	return out, mysqlx.Friendly(rows.Err())
}

// GetClient obtiene un cliente por ID.
func (s *Store) GetClient(ctx context.Context, id int64) (ClientRow, error) {
	row := s.DB.QueryRowContext(ctx, `SELECT `+clientColumns+` FROM vw_clientes WHERE id_cliente = ?`, id)
	c, err := scanClient(row)
	return c, mapNotFound(err)
}

// CreateClient llama sp_cliente_crear.
func (s *Store) CreateClient(ctx context.Context, nombre, telefono, direccion string) (int64, error) {
	return s.callOutID(ctx,
		`CALL sp_cliente_crear(?, ?, ?, @taxi_nuevo_id)`,
		nombre, telefono, direccion)
}

// UpdateClient llama sp_cliente_actualizar.
func (s *Store) UpdateClient(ctx context.Context, id int64, nombre, telefono, direccion string) error {
	return s.call(ctx, `CALL sp_cliente_actualizar(?, ?, ?, ?)`, id, nombre, telefono, direccion)
}

// RetireClient llama sp_cliente_retirar.
func (s *Store) RetireClient(ctx context.Context, id int64, motivo string) error {
	return s.call(ctx, `CALL sp_cliente_retirar(?, ?)`, id, motivo)
}

// ReactivateClient llama sp_cliente_reactivar.
func (s *Store) ReactivateClient(ctx context.Context, id int64) error {
	return s.call(ctx, `CALL sp_cliente_reactivar(?)`, id)
}

const driverColumns = `id_conductor, nombre, telefono, num_licencia, disponible, activo,
  estado_operativo, viajes_historicos, viajes_completados, viajes_activos,
  proximo_viaje, motivo_baja`

func scanDriver(sc interface{ Scan(...any) error }) (DriverRow, error) {
	var d DriverRow
	err := sc.Scan(&d.ID, &d.Nombre, &d.Telefono, &d.Licencia, &d.Disponible, &d.Activo,
		&d.EstadoOperativo, &d.ViajesHistoricos, &d.Completados, &d.ViajesActivos,
		&d.ProximoViaje, &d.MotivoBaja)
	return d, err
}

// ListDrivers consulta vw_conductores.
func (s *Store) ListDrivers(ctx context.Context, search string, includeInactive bool) ([]DriverRow, error) {
	q := `SELECT ` + driverColumns + ` FROM vw_conductores`
	var conds []string
	var args []any
	search = strings.TrimSpace(search)
	if search != "" {
		digits := onlyDigits(search)
		cond := `(nombre LIKE CONCAT('%', ?, '%') OR num_licencia LIKE CONCAT('%', ?, '%'))`
		args = append(args, search, strings.ToUpper(search))
		if digits != "" {
			cond = `(` + cond + ` OR telefono LIKE CONCAT('%', ?, '%'))`
			args = append(args, digits)
		}
		conds = append(conds, cond)
	}
	if !includeInactive {
		conds = append(conds, `activo = 1`)
	}
	if len(conds) > 0 {
		q += ` WHERE ` + strings.Join(conds, ` AND `)
	}
	q += ` ORDER BY activo DESC, nombre`
	rows, err := s.DB.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, mysqlx.Friendly(err)
	}
	defer rows.Close()
	var out []DriverRow
	for rows.Next() {
		d, err := scanDriver(rows)
		if err != nil {
			return nil, mysqlx.Friendly(err)
		}
		out = append(out, d)
	}
	return out, mysqlx.Friendly(rows.Err())
}

// ListAvailableDrivers consulta la vista de disponibilidad.
func (s *Store) ListAvailableDrivers(ctx context.Context) ([]DriverRow, error) {
	rows, err := s.DB.QueryContext(ctx,
		`SELECT `+driverColumns+` FROM vw_disponibilidad_conductores ORDER BY nombre`)
	if err != nil {
		return nil, mysqlx.Friendly(err)
	}
	defer rows.Close()
	var out []DriverRow
	for rows.Next() {
		d, err := scanDriver(rows)
		if err != nil {
			return nil, mysqlx.Friendly(err)
		}
		out = append(out, d)
	}
	return out, mysqlx.Friendly(rows.Err())
}

// GetDriver obtiene un conductor por ID.
func (s *Store) GetDriver(ctx context.Context, id int64) (DriverRow, error) {
	row := s.DB.QueryRowContext(ctx, `SELECT `+driverColumns+` FROM vw_conductores WHERE id_conductor = ?`, id)
	d, err := scanDriver(row)
	return d, mapNotFound(err)
}

// CreateDriver llama sp_conductor_crear.
func (s *Store) CreateDriver(ctx context.Context, nombre, telefono, licencia string) (int64, error) {
	return s.callOutID(ctx,
		`CALL sp_conductor_crear(?, ?, ?, @taxi_nuevo_id)`,
		nombre, telefono, licencia)
}

// UpdateDriver llama sp_conductor_actualizar.
func (s *Store) UpdateDriver(ctx context.Context, id int64, nombre, telefono, licencia string) error {
	return s.call(ctx, `CALL sp_conductor_actualizar(?, ?, ?, ?)`, id, nombre, telefono, licencia)
}

// SetDriverAvailability llama sp_conductor_disponibilidad.
func (s *Store) SetDriverAvailability(ctx context.Context, id int64, disponible bool) error {
	v := 0
	if disponible {
		v = 1
	}
	return s.call(ctx, `CALL sp_conductor_disponibilidad(?, ?)`, id, v)
}

// RetireDriver llama sp_conductor_retirar.
func (s *Store) RetireDriver(ctx context.Context, id int64, motivo string) error {
	return s.call(ctx, `CALL sp_conductor_retirar(?, ?)`, id, motivo)
}

// ReactivateDriver llama sp_conductor_reactivar.
func (s *Store) ReactivateDriver(ctx context.Context, id int64) error {
	return s.call(ctx, `CALL sp_conductor_reactivar(?)`, id)
}

const vehicleColumns = `id_vehiculo, placa, marca, modelo, capacidad, disponible, activo,
  estado_operativo, viajes_historicos, viajes_completados, viajes_activos,
  proximo_viaje, motivo_baja`

func scanVehicle(sc interface{ Scan(...any) error }) (VehicleRow, error) {
	var v VehicleRow
	err := sc.Scan(&v.ID, &v.Placa, &v.Marca, &v.Modelo, &v.Capacidad, &v.Disponible, &v.Activo,
		&v.EstadoOperativo, &v.ViajesHistoricos, &v.Completados, &v.ViajesActivos,
		&v.ProximoViaje, &v.MotivoBaja)
	return v, err
}

// ListVehicles consulta vw_vehiculos.
func (s *Store) ListVehicles(ctx context.Context, search string, includeInactive bool) ([]VehicleRow, error) {
	q := `SELECT ` + vehicleColumns + ` FROM vw_vehiculos`
	var conds []string
	var args []any
	search = strings.TrimSpace(search)
	if search != "" {
		plate := normalizePlate(search)
		cond := `(marca LIKE CONCAT('%', ?, '%') OR modelo LIKE CONCAT('%', ?, '%'))`
		args = append(args, search, search)
		if plate != "" {
			cond = `(` + cond + ` OR placa LIKE CONCAT('%', ?, '%'))`
			args = append(args, plate)
		}
		conds = append(conds, cond)
	}
	if !includeInactive {
		conds = append(conds, `activo = 1`)
	}
	if len(conds) > 0 {
		q += ` WHERE ` + strings.Join(conds, ` AND `)
	}
	q += ` ORDER BY activo DESC, placa`
	rows, err := s.DB.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, mysqlx.Friendly(err)
	}
	defer rows.Close()
	var out []VehicleRow
	for rows.Next() {
		v, err := scanVehicle(rows)
		if err != nil {
			return nil, mysqlx.Friendly(err)
		}
		out = append(out, v)
	}
	return out, mysqlx.Friendly(rows.Err())
}

// ListAvailableVehicles consulta la vista de disponibilidad.
func (s *Store) ListAvailableVehicles(ctx context.Context) ([]VehicleRow, error) {
	rows, err := s.DB.QueryContext(ctx,
		`SELECT `+vehicleColumns+` FROM vw_disponibilidad_vehiculos ORDER BY placa`)
	if err != nil {
		return nil, mysqlx.Friendly(err)
	}
	defer rows.Close()
	var out []VehicleRow
	for rows.Next() {
		v, err := scanVehicle(rows)
		if err != nil {
			return nil, mysqlx.Friendly(err)
		}
		out = append(out, v)
	}
	return out, mysqlx.Friendly(rows.Err())
}

// GetVehicle obtiene un vehículo por ID.
func (s *Store) GetVehicle(ctx context.Context, id int64) (VehicleRow, error) {
	row := s.DB.QueryRowContext(ctx, `SELECT `+vehicleColumns+` FROM vw_vehiculos WHERE id_vehiculo = ?`, id)
	v, err := scanVehicle(row)
	return v, mapNotFound(err)
}

// CreateVehicle llama sp_vehiculo_crear.
func (s *Store) CreateVehicle(ctx context.Context, placa, marca, modelo string, capacidad int) (int64, error) {
	return s.callOutID(ctx,
		`CALL sp_vehiculo_crear(?, ?, ?, ?, @taxi_nuevo_id)`,
		placa, marca, modelo, capacidad)
}

// UpdateVehicle llama sp_vehiculo_actualizar.
func (s *Store) UpdateVehicle(ctx context.Context, id int64, placa, marca, modelo string, capacidad int) error {
	return s.call(ctx, `CALL sp_vehiculo_actualizar(?, ?, ?, ?, ?)`, id, placa, marca, modelo, capacidad)
}

// SetVehicleAvailability llama sp_vehiculo_disponibilidad.
func (s *Store) SetVehicleAvailability(ctx context.Context, id int64, disponible bool) error {
	v := 0
	if disponible {
		v = 1
	}
	return s.call(ctx, `CALL sp_vehiculo_disponibilidad(?, ?)`, id, v)
}

// RetireVehicle llama sp_vehiculo_retirar.
func (s *Store) RetireVehicle(ctx context.Context, id int64, motivo string) error {
	return s.call(ctx, `CALL sp_vehiculo_retirar(?, ?)`, id, motivo)
}

// ReactivateVehicle llama sp_vehiculo_reactivar.
func (s *Store) ReactivateVehicle(ctx context.Context, id int64) error {
	return s.call(ctx, `CALL sp_vehiculo_reactivar(?)`, id)
}

// ListTariffs consulta vw_tarifas.
func (s *Store) ListTariffs(ctx context.Context, includeInactive bool) ([]TariffRow, error) {
	q := `SELECT id_tarifa, nombre, monto, activa FROM vw_tarifas`
	if !includeInactive {
		q += ` WHERE activa = 1`
	}
	q += ` ORDER BY activa DESC, nombre`
	rows, err := s.DB.QueryContext(ctx, q)
	if err != nil {
		return nil, mysqlx.Friendly(err)
	}
	defer rows.Close()
	var out []TariffRow
	for rows.Next() {
		var t TariffRow
		if err := rows.Scan(&t.ID, &t.Nombre, &t.Monto, &t.Activa); err != nil {
			return nil, mysqlx.Friendly(err)
		}
		out = append(out, t)
	}
	return out, mysqlx.Friendly(rows.Err())
}

// GetTariff obtiene una tarifa por ID.
func (s *Store) GetTariff(ctx context.Context, id int64) (TariffRow, error) {
	var t TariffRow
	err := s.DB.QueryRowContext(ctx,
		`SELECT id_tarifa, nombre, monto, activa FROM vw_tarifas WHERE id_tarifa = ?`, id).
		Scan(&t.ID, &t.Nombre, &t.Monto, &t.Activa)
	return t, mapNotFound(err)
}

// CreateTariff llama sp_tarifa_crear.
func (s *Store) CreateTariff(ctx context.Context, nombre string, monto float64) (int64, error) {
	return s.callOutID(ctx,
		`CALL sp_tarifa_crear(?, ?, @taxi_nuevo_id)`, nombre, monto)
}

// UpdateTariff llama sp_tarifa_actualizar.
func (s *Store) UpdateTariff(ctx context.Context, id int64, nombre string, monto float64, activa bool) error {
	a := 0
	if activa {
		a = 1
	}
	return s.call(ctx, `CALL sp_tarifa_actualizar(?, ?, ?, ?)`, id, nombre, monto, a)
}

func onlyDigits(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func normalizePlate(s string) string {
	var b strings.Builder
	for _, r := range strings.ToUpper(strings.TrimSpace(s)) {
		if (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		}
	}
	return b.String()
}
