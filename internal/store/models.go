package store

import (
	"database/sql"
	"time"
)

// ClientRow es una fila de vw_clientes.
type ClientRow struct {
	ID               int64
	Nombre           string
	Telefono         string
	Direccion        sql.NullString
	Activo           int
	MotivoBaja       sql.NullString
	ViajesHistoricos int
	ViajesActivos    int
	UltimoViaje      sql.NullTime
}

// DriverRow es una fila de vw_conductores / vw_disponibilidad_conductores.
type DriverRow struct {
	ID               int64
	Nombre           string
	Telefono         string
	Licencia         string
	Disponible       int
	Activo           int
	EstadoOperativo  string
	ViajesHistoricos int
	Completados      int
	ViajesActivos    int
	ProximoViaje     sql.NullTime
	MotivoBaja       sql.NullString
}

// VehicleRow es una fila de vw_vehiculos / vw_disponibilidad_vehiculos.
type VehicleRow struct {
	ID               int64
	Placa            string
	Marca            string
	Modelo           string
	Capacidad        int
	Disponible       int
	Activo           int
	EstadoOperativo  string
	ViajesHistoricos int
	Completados      int
	ViajesActivos    int
	ProximoViaje     sql.NullTime
	MotivoBaja       sql.NullString
}

// TariffRow es una fila de vw_tarifas.
type TariffRow struct {
	ID     int64
	Nombre string
	Monto  float64
	Activa int
}

// TripRow es una fila de vw_viajes_detalle.
type TripRow struct {
	ID                int64
	IDCliente         sql.NullInt64
	Cliente           string
	ClienteActivo     sql.NullInt64
	TelefonoContacto  string
	Origen            string
	Destino           string
	Modalidad         string
	FechaSolicitud    time.Time
	FechaSolicitada   time.Time
	FechaFinEstimada  time.Time
	Pasajeros         int
	IDConductor       sql.NullInt64
	Conductor         string
	LicenciaConductor sql.NullString
	IDVehiculo        sql.NullInt64
	Placa             string
	Vehiculo          string
	CapacidadVehiculo sql.NullInt64
	IDTarifa          sql.NullInt64
	TarifaReferencia  sql.NullString
	Tarifa            float64
	DuracionMin       int
	Estado            string
	Pagado            int
	IDPago            sql.NullInt64
	ImportePagado     sql.NullFloat64
	MetodoPago        sql.NullString
	FechaPago         sql.NullTime
	EstadoCobro       string
	TotalCobrado      float64
	FechaInicio       sql.NullTime
	FechaFin          sql.NullTime
}

// PaymentRow es una fila de vw_pagos_detalle.
type PaymentRow struct {
	ID          int64
	IDViaje     int64
	Importe     float64
	Metodo      string
	FechaPago   time.Time
	EstadoViaje string
	Cliente     string
	Telefono    string
	Origen      string
	Destino     string
	Conductor   string
	Placa       string
	Tarifa      float64
}

// IncomeDay es una fila de vw_ingresos_por_dia.
type IncomeDay struct {
	Fecha         time.Time
	NumPagos      int
	Total         float64
	Efectivo      float64
	Tarjeta       float64
	Transferencia float64
}

// DriverPerformance es el resultado agregado por conductor.
type DriverPerformance struct {
	ID        int64
	Nombre    string
	Viajes    int
	Facturado float64
	Cobrado   float64
	Pendiente float64
	// ViajesFuncion es el valor de fn_viajes_completados_conductor.
	ViajesFuncion int
}

// DriverFunctionSummary usa las funciones almacenadas del conductor.
type DriverFunctionSummary struct {
	ConductorID int64
	Viajes      int
	Ingresos    float64
}

// TripFilter son filtros opcionales para buscar viajes.
type TripFilter struct {
	Estado    string
	Texto     string
	Conductor string
	Placa     string
	Desde     time.Time
	Hasta     time.Time
}

// TripInput datos para crear o editar una solicitud.
type TripInput struct {
	IDCliente       sql.NullInt64
	Telefono        string
	Origen          string
	Destino         string
	Modalidad       string
	FechaSolicitada time.Time
	Pasajeros       int
	IDTarifa        sql.NullInt64
	TarifaAcordada  float64
}

// CountByState resume viajes por estado para el menú de informes.
type CountByState struct {
	Estado string
	Total  int
}

// Overview resume cifras generales.
type Overview struct {
	ClientesActivos      int
	ConductoresActivos   int
	VehiculosActivos     int
	PendientesAsignacion int
	EnCurso              int
	PendientesCobro      int
	IngresosHoy          float64
}
