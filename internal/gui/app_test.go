package gui

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"taxicentral/internal/config"
	"taxicentral/internal/store"
)

func newTestGUI(t *testing.T) (*App, fyne.Window) {
	t.Helper()
	application := test.NewApp()
	window := application.NewWindow("Test")
	backend := newFakeBackend()
	cfg := &config.Config{Role: config.RoleOperador, Database: "taxi_central", User: "taxi_operador"}
	a := New(backend, cfg, application, window)
	root := a.Build()
	window.SetContent(root)
	window.Resize(fyne.NewSize(1280, 800))
	a.refreshSync()
	return a, window
}

func TestDispatchBoardRenders(t *testing.T) {
	a, window := newTestGUI(t)
	if a.loading.Running() {
		t.Error("el indicador de carga no debería estar activo al inicio")
	}
	if !a.loading.Visible() {
		t.Log("el indicador de carga está oculto al inicio")
	} else {
		t.Error("el indicador de carga debería estar oculto al inicio")
	}
	if got := len(a.filteredTrips()); got != 6 {
		t.Fatalf("viajes filtrados = %d, se esperaban 6", got)
	}
	a.cardsMu.RLock()
	cards := len(a.cards)
	a.cardsMu.RUnlock()
	if cards != 4 {
		t.Fatalf("tarjetas activas = %d, se esperaban 4", cards)
	}
	if a.overview.IngresosHoy != 150 {
		t.Fatalf("ingresos = %v", a.overview.IngresosHoy)
	}
	captureWindow(t, "despacho", window)
}

func TestNavigationAllPages(t *testing.T) {
	a, window := newTestGUI(t)
	for _, page := range []string{"Despacho", "Clientes", "Conductores", "Vehículos", "Tarifas", "Pagos", "Informes", "Ajustes"} {
		a.setPage(page)
		if a.root == nil {
			t.Fatalf("raíz nula en página %s", page)
		}
	}
	a.setPage("Clientes")
	captureWindow(t, "clientes", window)
	a.setPage("Conductores")
	captureWindow(t, "conductores", window)
	a.setPage("Vehículos")
	captureWindow(t, "vehiculos", window)
	a.setPage("Pagos")
	captureWindow(t, "pagos", window)
	a.setPage("Informes")
	captureWindow(t, "informes", window)
}

func TestThemeVariants(t *testing.T) {
	a, window := newTestGUI(t)
	if a.dark {
		t.Fatal("el tema inicial debería ser claro en el fake")
	}
	a.toggleTheme()
	if !a.dark {
		t.Fatal("no cambió a oscuro")
	}
	captureWindow(t, "despacho-oscuro", window)
	a.setAccent(AccentNY)
	if a.accent != AccentNY {
		t.Fatal("no cambió el acento")
	}
	captureWindow(t, "despacho-ny", window)
	a.setAccent(AccentCDMX)
	a.toggleTheme()
	captureWindow(t, "despacho-claro", window)
}

func TestBuildTripInput(t *testing.T) {
	backend := newFakeBackend()
	future := time.Now().Add(24 * time.Hour).Format("2006-01-02 15:04")
	in, err := buildTripInput(1, backend.clients, "5551000001", "Origen", "Destino", 2,
		"Programado", future, 1, backend.tariffs, "150.00")
	if err != nil {
		t.Fatal(err)
	}
	if in.IDCliente.Int64 != 1 || in.TarifaAcordada != 150 || in.Modalidad != "PROGRAMADO" {
		t.Fatalf("entrada inesperada: %+v", in)
	}
	if _, err := buildTripInput(0, backend.clients, "123", "Origen", "Destino", 1,
		"Inmediato", "", 0, backend.tariffs, "80"); err == nil {
		t.Fatal("se esperaba rechazo del teléfono inválido")
	}
	if _, err := buildTripInput(1, backend.clients, "5551000001", "Origen", "Destino", 2,
		"Programado", "2000-01-01 10:00", 1, backend.tariffs, "150"); err == nil {
		t.Fatal("se esperaba rechazo de fecha pasada")
	}
}

func TestEstimatedProgress(t *testing.T) {
	backend := newFakeBackend()
	now := time.Now()
	assigned := backend.trips[1]
	p := EstimateTripProgress(assigned, now)
	if p.Value <= 0 || p.Value >= 1 {
		t.Fatalf("progreso asignado = %v", p.Value)
	}
	if p.Label == "" || p.Detail == "" {
		t.Fatal("la ETA debe explicar que es estimada")
	}
	inProgress := backend.trips[2]
	p = EstimateTripProgress(inProgress, now)
	if p.Value <= 0 || p.Value >= 1 {
		t.Fatalf("progreso en curso = %v", p.Value)
	}
	paid := backend.trips[4]
	if EstimateTripProgress(paid, now).Value != 1 {
		t.Fatal("un viaje pagado debe estar al 100%")
	}
}

func TestBackendFlowThroughGUI(t *testing.T) {
	a, _ := newTestGUI(t)
	backend := a.backend.(*fakeBackend)
	in := store.TripInput{Telefono: "5559999999", Origen: "Origen nuevo", Destino: "Destino nuevo",
		Modalidad: "INMEDIATO", FechaSolicitada: time.Now(), Pasajeros: 2, TarifaAcordada: 80}
	id, err := backend.CreateTrip(a.ctx(), in)
	if err != nil {
		t.Fatal(err)
	}
	if err := backend.AssignTrip(a.ctx(), id, 1, 1); err != nil {
		t.Fatal(err)
	}
	if err := backend.UpdateTripState(a.ctx(), id, "EN_CURSO"); err != nil {
		t.Fatal(err)
	}
	if err := backend.UpdateTripState(a.ctx(), id, "COMPLETADO"); err != nil {
		t.Fatal(err)
	}
	if err := backend.RegisterPayment(a.ctx(), id, 80, "EFECTIVO"); err != nil {
		t.Fatal(err)
	}
	trip, err := backend.GetTrip(a.ctx(), id)
	if err != nil {
		t.Fatal(err)
	}
	if trip.Estado != "COMPLETADO" || trip.Pagado != 1 || trip.EstadoCobro != "PAGADO" {
		t.Fatalf("flujo incompleto: %+v", trip)
	}
}

func captureWindow(t *testing.T, name string, window fyne.Window) {
	t.Helper()
	dir := os.Getenv("TAXI_GUI_EVIDENCE_DIR")
	if dir == "" {
		dir = t.TempDir()
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, name+".png")
	img := window.Canvas().Capture()
	if img == nil {
		t.Fatal("captura nula")
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
	t.Logf("captura GUI: %s", path)
}
