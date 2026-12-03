// Package gui implementa la interfaz gráfica local de despacho.
package gui

import (
	"context"
	"time"

	"taxicentral/internal/store"
)

// Backend es el contrato que consume la interfaz. *store.Store lo satisface,
// de modo que la GUI comparte exactamente las mismas vistas, procedimientos,
// funciones y permisos que el CLI.
type Backend interface {
	GetSessionInfo(ctx context.Context) (store.SessionInfo, error)
	GetOverview(ctx context.Context) (store.Overview, error)

	ListClients(ctx context.Context, search string, includeInactive bool) ([]store.ClientRow, error)
	CreateClient(ctx context.Context, nombre, telefono, direccion string) (int64, error)
	UpdateClient(ctx context.Context, id int64, nombre, telefono, direccion string) error
	RetireClient(ctx context.Context, id int64, motivo string) error
	ReactivateClient(ctx context.Context, id int64) error
	TripsByClient(ctx context.Context, id int64) ([]store.TripRow, error)

	ListDrivers(ctx context.Context, search string, includeInactive bool) ([]store.DriverRow, error)
	ListAvailableDrivers(ctx context.Context) ([]store.DriverRow, error)
	CreateDriver(ctx context.Context, nombre, telefono, licencia string) (int64, error)
	UpdateDriver(ctx context.Context, id int64, nombre, telefono, licencia string) error
	SetDriverAvailability(ctx context.Context, id int64, disponible bool) error
	RetireDriver(ctx context.Context, id int64, motivo string) error
	ReactivateDriver(ctx context.Context, id int64) error
	TripsByDriver(ctx context.Context, id int64) ([]store.TripRow, error)
	DriverSummaryForPeriod(ctx context.Context, id int64, desde, hasta time.Time) (store.DriverFunctionSummary, error)

	ListVehicles(ctx context.Context, search string, includeInactive bool) ([]store.VehicleRow, error)
	ListAvailableVehicles(ctx context.Context) ([]store.VehicleRow, error)
	CreateVehicle(ctx context.Context, placa, marca, modelo string, capacidad int) (int64, error)
	UpdateVehicle(ctx context.Context, id int64, placa, marca, modelo string, capacidad int) error
	SetVehicleAvailability(ctx context.Context, id int64, disponible bool) error
	RetireVehicle(ctx context.Context, id int64, motivo string) error
	ReactivateVehicle(ctx context.Context, id int64) error
	TripsByVehicle(ctx context.Context, id int64) ([]store.TripRow, error)

	ListTariffs(ctx context.Context, includeInactive bool) ([]store.TariffRow, error)
	CreateTariff(ctx context.Context, nombre string, monto float64) (int64, error)
	UpdateTariff(ctx context.Context, id int64, nombre string, monto float64, activa bool) error

	ListTrips(ctx context.Context, f store.TripFilter) ([]store.TripRow, error)
	PendingTrips(ctx context.Context) ([]store.TripRow, error)
	InProgressTrips(ctx context.Context) ([]store.TripRow, error)
	UnpaidTrips(ctx context.Context) ([]store.TripRow, error)
	GetTrip(ctx context.Context, id int64) (store.TripRow, error)
	CreateTrip(ctx context.Context, in store.TripInput) (int64, error)
	UpdateTrip(ctx context.Context, id int64, in store.TripInput) error
	AssignTrip(ctx context.Context, id, idDriver, idVehicle int64) error
	UpdateTripState(ctx context.Context, id int64, estado string) error

	RegisterPayment(ctx context.Context, id int64, importe float64, metodo string) error
	ListPayments(ctx context.Context, desde, hasta time.Time) ([]store.PaymentRow, error)
	IncomeForPeriod(ctx context.Context, desde, hasta time.Time) (float64, error)
	DailyIncome(ctx context.Context, desde, hasta time.Time) ([]store.IncomeDay, error)
	DriverPerformance(ctx context.Context, desde, hasta time.Time) ([]store.DriverPerformance, error)
}

var _ Backend = (*store.Store)(nil)
