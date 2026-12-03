package gui

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"taxicentral/internal/store"
)

// fakeBackend implementa sólo las operaciones necesarias para pruebas de UI;
// los demás métodos del contrato quedan disponibles por el Backend embebido.
type fakeBackend struct {
	Backend
	trips    []store.TripRow
	clients  []store.ClientRow
	drivers  []store.DriverRow
	vehicles []store.VehicleRow
	tariffs  []store.TariffRow
	payments []store.PaymentRow
	nextID   int64
}

func newFakeBackend() *fakeBackend {
	now := time.Now()
	f := &fakeBackend{nextID: 100}
	f.clients = []store.ClientRow{
		{ID: 1, Nombre: "Ana López", Telefono: "5551000001", Direccion: sql.NullString{String: "Av. Reforma 100", Valid: true}, Activo: 1, ViajesHistoricos: 2},
		{ID: 2, Nombre: "Carlos Ramírez", Telefono: "5551000002", Activo: 1, ViajesHistoricos: 1},
	}
	f.drivers = []store.DriverRow{
		{ID: 1, Nombre: "Luis Torres", Telefono: "5552000001", Licencia: "LIC-0001", Disponible: 1, Activo: 1, EstadoOperativo: "DISPONIBLE"},
		{ID: 2, Nombre: "Rosa Vargas", Telefono: "5552000002", Licencia: "LIC-0002", Disponible: 1, Activo: 1, EstadoOperativo: "DISPONIBLE"},
	}
	f.vehicles = []store.VehicleRow{
		{ID: 1, Placa: "ABC1234", Marca: "Nissan", Modelo: "Versa", Capacidad: 4, Disponible: 1, Activo: 1, EstadoOperativo: "DISPONIBLE"},
		{ID: 2, Placa: "XYZ5678", Marca: "Chevrolet", Modelo: "Aveo", Capacidad: 2, Disponible: 1, Activo: 1, EstadoOperativo: "DISPONIBLE"},
	}
	f.tariffs = []store.TariffRow{{ID: 1, Nombre: "Viaje corto", Monto: 80, Activa: 1}, {ID: 2, Nombre: "Viaje largo", Monto: 250, Activa: 1}}
	f.trips = []store.TripRow{
		{ID: 1, Cliente: "OCASIONAL", TelefonoContacto: "5553000006", Origen: "Calle 5 de Mayo", Destino: "Museo de Antropología",
			Modalidad: "INMEDIATO", FechaSolicitud: now, FechaSolicitada: now, FechaFinEstimada: now.Add(time.Hour),
			Pasajeros: 1, Conductor: "SIN ASIGNAR", Placa: "SIN ASIGNAR", Vehiculo: "SIN ASIGNAR", Tarifa: 80, DuracionMin: 60, Estado: "SOLICITADO", EstadoCobro: "NO APLICA"},
		{ID: 2, IDCliente: sql.NullInt64{Int64: 1, Valid: true}, Cliente: "Ana López", TelefonoContacto: "5551000001",
			Origen: "Av. Reforma 100", Destino: "Aeropuerto", Modalidad: "PROGRAMADO", FechaSolicitud: now.Add(-time.Hour),
			FechaSolicitada: now.Add(20 * time.Minute), FechaFinEstimada: now.Add(80 * time.Minute), Pasajeros: 2,
			IDConductor: sql.NullInt64{Int64: 1, Valid: true}, Conductor: "Luis Torres", IDVehiculo: sql.NullInt64{Int64: 1, Valid: true},
			Placa: "ABC1234", Vehiculo: "Nissan Versa", Tarifa: 150, DuracionMin: 60, Estado: "ASIGNADO", EstadoCobro: "NO APLICA"},
		{ID: 3, Cliente: "Ana López", TelefonoContacto: "5551000001", Origen: "Reforma", Destino: "Zócalo",
			FechaSolicitud: now.Add(-20 * time.Minute), FechaSolicitada: now.Add(-20 * time.Minute), FechaInicio: sql.NullTime{Time: now.Add(-10 * time.Minute), Valid: true},
			IDConductor: sql.NullInt64{Int64: 2, Valid: true}, Conductor: "Rosa Vargas", Placa: "XYZ5678", Vehiculo: "Chevrolet Aveo",
			Tarifa: 200, DuracionMin: 60, Estado: "EN_CURSO", EstadoCobro: "NO APLICA"},
		{ID: 4, Cliente: "Carlos Ramírez", TelefonoContacto: "5551000002", Origen: "Juárez", Destino: "Estadio",
			FechaSolicitud: now.Add(-2 * time.Hour), FechaSolicitada: now.Add(-2 * time.Hour), FechaInicio: sql.NullTime{Time: now.Add(-2 * time.Hour), Valid: true},
			FechaFin: sql.NullTime{Time: now.Add(-time.Hour), Valid: true}, Conductor: "Luis Torres", Placa: "ABC1234", Vehiculo: "Nissan Versa",
			Tarifa: 250, DuracionMin: 60, Estado: "COMPLETADO", EstadoCobro: "PENDIENTE DE COBRO"},
		{ID: 5, Cliente: "Ana López", TelefonoContacto: "5551000001", Origen: "Reforma", Destino: "Zócalo",
			FechaSolicitud: now.Add(-3 * time.Hour), FechaSolicitada: now.Add(-3 * time.Hour), FechaInicio: sql.NullTime{Time: now.Add(-3 * time.Hour), Valid: true},
			FechaFin: sql.NullTime{Time: now.Add(-2 * time.Hour), Valid: true}, Conductor: "Luis Torres", Placa: "ABC1234", Vehiculo: "Nissan Versa",
			Tarifa: 150, DuracionMin: 60, Estado: "COMPLETADO", EstadoCobro: "PAGADO", IDPago: sql.NullInt64{Int64: 1, Valid: true},
			ImportePagado: sql.NullFloat64{Float64: 150, Valid: true}, MetodoPago: sql.NullString{String: "EFECTIVO", Valid: true}, TotalCobrado: 150, Pagado: 1},
		{ID: 6, Cliente: "OCASIONAL", TelefonoContacto: "5553000008", Origen: "Origen", Destino: "Destino",
			FechaSolicitud: now.Add(-time.Hour), FechaSolicitada: now.Add(-time.Hour), Conductor: "SIN ASIGNAR", Placa: "SIN ASIGNAR",
			Tarifa: 80, DuracionMin: 60, Estado: "CANCELADO", EstadoCobro: "NO APLICA (CANCELADO)"},
	}
	f.payments = []store.PaymentRow{{ID: 1, IDViaje: 5, Importe: 150, Metodo: "EFECTIVO", FechaPago: now, EstadoViaje: "COMPLETADO", Cliente: "Ana López", Conductor: "Luis Torres", Placa: "ABC1234", Tarifa: 150}}
	return f
}

func (f *fakeBackend) GetSessionInfo(context.Context) (store.SessionInfo, error) {
	return store.SessionInfo{CurrentUser: "taxi_operador@demo", Database: "taxi_central", Version: "MariaDB-demo", ServerTime: time.Now()}, nil
}

func (f *fakeBackend) GetOverview(context.Context) (store.Overview, error) {
	o := store.Overview{ClientesActivos: len(f.clients), ConductoresActivos: len(f.drivers), VehiculosActivos: len(f.vehicles)}
	for _, t := range f.trips {
		switch t.Estado {
		case "SOLICITADO":
			o.PendientesAsignacion++
		case "EN_CURSO":
			o.EnCurso++
		case "COMPLETADO":
			if t.Pagado == 0 {
				o.PendientesCobro++
			}
		}
	}
	o.IngresosHoy = 150
	return o, nil
}

func (f *fakeBackend) ListTrips(_ context.Context, filter store.TripFilter) ([]store.TripRow, error) {
	var out []store.TripRow
	for _, t := range f.trips {
		if filter.Estado != "" && t.Estado != filter.Estado {
			continue
		}
		out = append(out, t)
	}
	return out, nil
}

func (f *fakeBackend) ListClients(context.Context, string, bool) ([]store.ClientRow, error) {
	return append([]store.ClientRow(nil), f.clients...), nil
}
func (f *fakeBackend) ListDrivers(context.Context, string, bool) ([]store.DriverRow, error) {
	return append([]store.DriverRow(nil), f.drivers...), nil
}
func (f *fakeBackend) ListVehicles(context.Context, string, bool) ([]store.VehicleRow, error) {
	return append([]store.VehicleRow(nil), f.vehicles...), nil
}
func (f *fakeBackend) ListTariffs(context.Context, bool) ([]store.TariffRow, error) {
	return append([]store.TariffRow(nil), f.tariffs...), nil
}
func (f *fakeBackend) ListPayments(context.Context, time.Time, time.Time) ([]store.PaymentRow, error) {
	return append([]store.PaymentRow(nil), f.payments...), nil
}
func (f *fakeBackend) ListAvailableDrivers(context.Context) ([]store.DriverRow, error) {
	var out []store.DriverRow
	for _, d := range f.drivers {
		if d.Activo == 1 && d.Disponible == 1 {
			out = append(out, d)
		}
	}
	return out, nil
}
func (f *fakeBackend) ListAvailableVehicles(context.Context) ([]store.VehicleRow, error) {
	var out []store.VehicleRow
	for _, v := range f.vehicles {
		if v.Activo == 1 && v.Disponible == 1 {
			out = append(out, v)
		}
	}
	return out, nil
}

func (f *fakeBackend) GetTrip(_ context.Context, id int64) (store.TripRow, error) {
	for _, t := range f.trips {
		if t.ID == id {
			return t, nil
		}
	}
	return store.TripRow{}, fmt.Errorf("viaje no encontrado")
}

func (f *fakeBackend) CreateTrip(_ context.Context, in store.TripInput) (int64, error) {
	f.nextID++
	t := store.TripRow{ID: f.nextID, IDCliente: in.IDCliente, Cliente: "OCASIONAL", TelefonoContacto: in.Telefono,
		Origen: in.Origen, Destino: in.Destino, Modalidad: in.Modalidad, FechaSolicitud: time.Now(),
		FechaSolicitada: in.FechaSolicitada, FechaFinEstimada: in.FechaSolicitada.Add(time.Hour),
		Pasajeros: in.Pasajeros, Conductor: "SIN ASIGNAR", Placa: "SIN ASIGNAR", Vehiculo: "SIN ASIGNAR",
		Tarifa: in.TarifaAcordada, DuracionMin: 60, Estado: "SOLICITADO", EstadoCobro: "NO APLICA"}
	if in.IDCliente.Valid && len(f.clients) > 0 {
		t.Cliente = f.clients[0].Nombre
	}
	f.trips = append([]store.TripRow{t}, f.trips...)
	return t.ID, nil
}

func (f *fakeBackend) UpdateTrip(_ context.Context, id int64, in store.TripInput) error {
	for i := range f.trips {
		if f.trips[i].ID == id {
			f.trips[i].Origen = in.Origen
			f.trips[i].Destino = in.Destino
			f.trips[i].TelefonoContacto = in.Telefono
			f.trips[i].Tarifa = in.TarifaAcordada
			return nil
		}
	}
	return fmt.Errorf("viaje no encontrado")
}

func (f *fakeBackend) AssignTrip(_ context.Context, id, driverID, vehicleID int64) error {
	for i := range f.trips {
		if f.trips[i].ID == id {
			f.trips[i].Estado = "ASIGNADO"
			f.trips[i].IDConductor = sql.NullInt64{Int64: driverID, Valid: true}
			f.trips[i].IDVehiculo = sql.NullInt64{Int64: vehicleID, Valid: true}
			f.trips[i].Conductor = f.drivers[0].Nombre
			f.trips[i].Placa = f.vehicles[0].Placa
			f.trips[i].Vehiculo = f.vehicles[0].Marca + " " + f.vehicles[0].Modelo
			return nil
		}
	}
	return fmt.Errorf("viaje no encontrado")
}

func (f *fakeBackend) UpdateTripState(_ context.Context, id int64, estado string) error {
	for i := range f.trips {
		if f.trips[i].ID == id {
			f.trips[i].Estado = estado
			if estado == "EN_CURSO" {
				f.trips[i].FechaInicio = sql.NullTime{Time: time.Now(), Valid: true}
			}
			if estado == "COMPLETADO" {
				f.trips[i].FechaFin = sql.NullTime{Time: time.Now(), Valid: true}
				f.trips[i].EstadoCobro = "PENDIENTE DE COBRO"
			}
			return nil
		}
	}
	return fmt.Errorf("viaje no encontrado")
}

func (f *fakeBackend) RegisterPayment(_ context.Context, id int64, importe float64, metodo string) error {
	for i := range f.trips {
		if f.trips[i].ID == id {
			if f.trips[i].Estado != "COMPLETADO" {
				return fmt.Errorf("Solo se puede pagar un viaje COMPLETADO")
			}
			if f.trips[i].Pagado == 1 {
				return fmt.Errorf("El viaje ya tiene un pago registrado")
			}
			if importe != f.trips[i].Tarifa {
				return fmt.Errorf("El importe debe ser exactamente igual a la tarifa acordada")
			}
			f.nextID++
			f.trips[i].IDPago = sql.NullInt64{Int64: f.nextID, Valid: true}
			f.trips[i].Pagado = 1
			f.trips[i].ImportePagado = sql.NullFloat64{Float64: importe, Valid: true}
			f.trips[i].MetodoPago = sql.NullString{String: metodo, Valid: true}
			f.trips[i].EstadoCobro = "PAGADO"
			f.trips[i].TotalCobrado = importe
			f.payments = append(f.payments, store.PaymentRow{ID: f.nextID, IDViaje: id, Importe: importe, Metodo: metodo, FechaPago: time.Now()})
			return nil
		}
	}
	return fmt.Errorf("viaje no encontrado")
}

func (f *fakeBackend) TripsByClient(_ context.Context, id int64) ([]store.TripRow, error) {
	var out []store.TripRow
	for _, t := range f.trips {
		if t.IDCliente.Valid && t.IDCliente.Int64 == id {
			out = append(out, t)
		}
	}
	return out, nil
}
func (f *fakeBackend) TripsByDriver(_ context.Context, id int64) ([]store.TripRow, error) {
	var out []store.TripRow
	for _, t := range f.trips {
		if t.IDConductor.Valid && t.IDConductor.Int64 == id {
			out = append(out, t)
		}
	}
	return out, nil
}
func (f *fakeBackend) TripsByVehicle(_ context.Context, id int64) ([]store.TripRow, error) {
	var out []store.TripRow
	for _, t := range f.trips {
		if t.IDVehiculo.Valid && t.IDVehiculo.Int64 == id {
			out = append(out, t)
		}
	}
	return out, nil
}

func (f *fakeBackend) CreateClient(_ context.Context, nombre, telefono, direccion string) (int64, error) {
	f.nextID++
	f.clients = append(f.clients, store.ClientRow{ID: f.nextID, Nombre: nombre, Telefono: telefono,
		Direccion: sql.NullString{String: direccion, Valid: direccion != ""}, Activo: 1})
	return f.nextID, nil
}
func (f *fakeBackend) UpdateClient(_ context.Context, id int64, nombre, telefono, direccion string) error {
	for i := range f.clients {
		if f.clients[i].ID == id {
			f.clients[i].Nombre = nombre
			f.clients[i].Telefono = telefono
			f.clients[i].Direccion = sql.NullString{String: direccion, Valid: direccion != ""}
			return nil
		}
	}
	return fmt.Errorf("cliente no encontrado")
}
func (f *fakeBackend) RetireClient(_ context.Context, id int64, motivo string) error {
	for i := range f.clients {
		if f.clients[i].ID == id {
			f.clients[i].Activo = 0
			return nil
		}
	}
	return fmt.Errorf("cliente no encontrado")
}
func (f *fakeBackend) ReactivateClient(_ context.Context, id int64) error {
	for i := range f.clients {
		if f.clients[i].ID == id {
			f.clients[i].Activo = 1
			return nil
		}
	}
	return fmt.Errorf("cliente no encontrado")
}
func (f *fakeBackend) CreateDriver(_ context.Context, nombre, telefono, licencia string) (int64, error) {
	f.nextID++
	f.drivers = append(f.drivers, store.DriverRow{ID: f.nextID, Nombre: nombre, Telefono: telefono, Licencia: licencia, Activo: 1, Disponible: 1, EstadoOperativo: "DISPONIBLE"})
	return f.nextID, nil
}
func (f *fakeBackend) UpdateDriver(_ context.Context, id int64, nombre, telefono, licencia string) error {
	for i := range f.drivers {
		if f.drivers[i].ID == id {
			f.drivers[i].Nombre = nombre
			f.drivers[i].Telefono = telefono
			f.drivers[i].Licencia = licencia
			return nil
		}
	}
	return fmt.Errorf("conductor no encontrado")
}
func (f *fakeBackend) SetDriverAvailability(_ context.Context, id int64, disponible bool) error {
	for i := range f.drivers {
		if f.drivers[i].ID == id {
			if disponible {
				f.drivers[i].Disponible = 1
			} else {
				f.drivers[i].Disponible = 0
			}
			return nil
		}
	}
	return fmt.Errorf("conductor no encontrado")
}
func (f *fakeBackend) RetireDriver(_ context.Context, id int64, motivo string) error {
	for i := range f.drivers {
		if f.drivers[i].ID == id {
			f.drivers[i].Activo = 0
			return nil
		}
	}
	return fmt.Errorf("conductor no encontrado")
}
func (f *fakeBackend) ReactivateDriver(_ context.Context, id int64) error {
	for i := range f.drivers {
		if f.drivers[i].ID == id {
			f.drivers[i].Activo = 1
			return nil
		}
	}
	return fmt.Errorf("conductor no encontrado")
}
func (f *fakeBackend) CreateVehicle(_ context.Context, placa, marca, modelo string, capacidad int) (int64, error) {
	f.nextID++
	f.vehicles = append(f.vehicles, store.VehicleRow{ID: f.nextID, Placa: placa, Marca: marca, Modelo: modelo, Capacidad: capacidad, Activo: 1, Disponible: 1, EstadoOperativo: "DISPONIBLE"})
	return f.nextID, nil
}
func (f *fakeBackend) UpdateVehicle(_ context.Context, id int64, placa, marca, modelo string, capacidad int) error {
	for i := range f.vehicles {
		if f.vehicles[i].ID == id {
			f.vehicles[i].Placa = placa
			f.vehicles[i].Marca = marca
			f.vehicles[i].Modelo = modelo
			f.vehicles[i].Capacidad = capacidad
			return nil
		}
	}
	return fmt.Errorf("vehículo no encontrado")
}
func (f *fakeBackend) SetVehicleAvailability(_ context.Context, id int64, disponible bool) error {
	for i := range f.vehicles {
		if f.vehicles[i].ID == id {
			if disponible {
				f.vehicles[i].Disponible = 1
			} else {
				f.vehicles[i].Disponible = 0
			}
			return nil
		}
	}
	return fmt.Errorf("vehículo no encontrado")
}
func (f *fakeBackend) RetireVehicle(_ context.Context, id int64, motivo string) error {
	for i := range f.vehicles {
		if f.vehicles[i].ID == id {
			f.vehicles[i].Activo = 0
			return nil
		}
	}
	return fmt.Errorf("vehículo no encontrado")
}
func (f *fakeBackend) ReactivateVehicle(_ context.Context, id int64) error {
	for i := range f.vehicles {
		if f.vehicles[i].ID == id {
			f.vehicles[i].Activo = 1
			return nil
		}
	}
	return fmt.Errorf("vehículo no encontrado")
}
func (f *fakeBackend) CreateTariff(_ context.Context, nombre string, monto float64) (int64, error) {
	f.nextID++
	f.tariffs = append(f.tariffs, store.TariffRow{ID: f.nextID, Nombre: nombre, Monto: monto, Activa: 1})
	return f.nextID, nil
}
func (f *fakeBackend) UpdateTariff(_ context.Context, id int64, nombre string, monto float64, activa bool) error {
	for i := range f.tariffs {
		if f.tariffs[i].ID == id {
			f.tariffs[i].Nombre = nombre
			f.tariffs[i].Monto = monto
			if activa {
				f.tariffs[i].Activa = 1
			} else {
				f.tariffs[i].Activa = 0
			}
			return nil
		}
	}
	return fmt.Errorf("tarifa no encontrada")
}

func (f *fakeBackend) IncomeForPeriod(context.Context, time.Time, time.Time) (float64, error) {
	return 730, nil
}
func (f *fakeBackend) DailyIncome(context.Context, time.Time, time.Time) ([]store.IncomeDay, error) {
	return []store.IncomeDay{{Fecha: time.Now(), NumPagos: 2, Total: 330, Efectivo: 330}}, nil
}
func (f *fakeBackend) DriverPerformance(context.Context, time.Time, time.Time) ([]store.DriverPerformance, error) {
	return []store.DriverPerformance{{ID: 1, Nombre: "Luis Torres", Viajes: 2, Facturado: 330, Cobrado: 330, Pendiente: 0, ViajesFuncion: 2}}, nil
}
func (f *fakeBackend) DriverSummaryForPeriod(context.Context, int64, time.Time, time.Time) (store.DriverFunctionSummary, error) {
	return store.DriverFunctionSummary{ConductorID: 1, Viajes: 2, Ingresos: 330}, nil
}
