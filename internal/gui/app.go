package gui

import (
	"context"
	"embed"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"taxicentral/internal/config"
	"taxicentral/internal/store"
)

//go:embed assets/taxi-central.svg
var taxiLogoBytes embed.FS

type App struct {
	backend Backend
	cfg     *config.Config
	app     fyne.App
	window  fyne.Window

	root    fyne.CanvasObject
	content *fyne.Container

	page        string
	dark        bool
	accent      Accent
	autoRefresh bool
	query       string

	trips       []store.TripRow
	clients     []store.ClientRow
	drivers     []store.DriverRow
	vehicles    []store.VehicleRow
	tariffs     []store.TariffRow
	payments    []store.PaymentRow
	overview    store.Overview
	session     store.SessionInfo
	lastRefresh time.Time

	statusLabel  *widget.Label
	refreshLabel *widget.Label
	loading      *widget.ProgressBarInfinite
	searchEntry  *widget.Entry

	cardsMu sync.RWMutex
	cards   []*tripCardView

	dataMu     sync.RWMutex
	refreshing atomic.Bool
	stopCh     chan struct{}
	stopOnce   sync.Once
}

// New crea la aplicación gráfica sobre el backend compartido.
func New(backend Backend, cfg *config.Config, application fyne.App, window fyne.Window) *App {
	a := &App{
		backend:      backend,
		cfg:          cfg,
		app:          application,
		window:       window,
		page:         "Despacho",
		accent:       AccentCDMX,
		autoRefresh:  true,
		statusLabel:  widget.NewLabel(""),
		refreshLabel: widget.NewLabel(""),
		loading:      widget.NewProgressBarInfinite(),
		stopCh:       make(chan struct{}),
	}
	a.loading.Hide()
	a.searchEntry = widget.NewEntry()
	a.searchEntry.SetPlaceHolder("Buscar ID, cliente, origen, conductor o placa…")
	a.searchEntry.OnChanged = func(s string) {
		a.query = s
		a.renderPage()
	}
	if logo, err := taxiLogoBytes.ReadFile("assets/taxi-central.svg"); err == nil {
		res := fyne.NewStaticResource("taxi-central.svg", logo)
		a.app.SetIcon(res)
	}
	return a
}

func (a *App) canWrite() bool { return a.cfg != nil && a.cfg.CanWrite() }

func (a *App) ctx() context.Context { return context.Background() }

// Build construye la interfaz y carga las preferencias del usuario.
func (a *App) Build() fyne.CanvasObject {
	prefs := a.app.Preferences()
	a.dark = prefs.BoolWithFallback("taxi.dark", false)
	if v := prefs.StringWithFallback("taxi.accent", string(AccentCDMX)); v == string(AccentNY) {
		a.accent = AccentNY
	}
	a.autoRefresh = prefs.BoolWithFallback("taxi.autorefresh", true)
	a.app.Settings().SetTheme(NewTaxiTheme(a.dark, a.accent))
	a.root = a.buildRoot()
	return a.root
}

// Run abre la ventana y arranca el ciclo de actualización.
func (a *App) Run() {
	a.window.SetContent(a.Build())
	a.refreshSync()
	a.window.SetOnClosed(a.stopTimers)
	a.startTimers()
	a.window.ShowAndRun()
	a.stopTimers()
}

func (a *App) startTimers() {
	go func() {
		eta := time.NewTicker(time.Second)
		refresh := time.NewTicker(15 * time.Second)
		defer eta.Stop()
		defer refresh.Stop()
		for {
			select {
			case now := <-eta.C:
				a.cardsMu.RLock()
				cards := append([]*tripCardView(nil), a.cards...)
				a.cardsMu.RUnlock()
				fyne.Do(func() {
					for _, card := range cards {
						card.update(now)
					}
				})
			case <-refresh.C:
				if a.autoRefresh {
					a.refreshAsync()
				}
			case <-a.stopCh:
				return
			}
		}
	}()
}

func (a *App) stopTimers() {
	a.stopOnce.Do(func() { close(a.stopCh) })
}

func (a *App) buildRoot() fyne.CanvasObject {
	header := a.buildHeader()
	sidebar := a.buildSidebar()
	a.content = container.NewStack()
	a.renderPage()
	footer := container.NewVBox(
		container.NewHBox(a.statusLabel, layout.NewSpacer(), a.refreshLabel),
	)
	return container.NewBorder(header, footer, sidebar, nil, a.content)
}

func (a *App) buildHeader() fyne.CanvasObject {
	brand := newMutedLabel("TAXI CENTRAL · Despacho local")
	brand.TextStyle.Bold = true
	brand.SizeName = theme.SizeNameHeadingText

	var buttons []fyne.CanvasObject
	if a.canWrite() {
		buttons = append(buttons, newActionButton("Nuevo viaje", widget.HighImportance, a.openNewTripDialog))
	}
	buttons = append(buttons,
		newActionButton("Actualizar", widget.MediumImportance, a.refreshAsync),
		newActionButton(a.themeButtonText(), widget.MediumImportance, a.toggleTheme),
	)
	content := container.NewHBox(brand, layout.NewSpacer(), container.NewHBox(buttons...))

	var strip fyne.CanvasObject
	if a.accent == AccentNY {
		strip = dominoRaster(a.accent, a.dark)
	} else {
		strip = &canvas.Rectangle{FillColor: accentColor(a.accent)}
	}
	return container.NewVBox(container.New(fixedHeightLayout{height: 8}, strip), container.NewPadded(content))
}

func (a *App) themeButtonText() string {
	if a.dark {
		return "Tema claro"
	}
	return "Tema oscuro"
}

func (a *App) buildSidebar() fyne.CanvasObject {
	items := []string{"Despacho", "Clientes", "Conductores", "Vehículos", "Tarifas", "Pagos", "Informes", "Ajustes"}
	var buttons []fyne.CanvasObject
	for _, item := range items {
		item := item
		importance := widget.MediumImportance
		if item == a.page {
			importance = widget.HighImportance
		}
		buttons = append(buttons, newActionButton(item, importance, func() { a.setPage(item) }))
	}
	info := newMutedLabel(a.connectionText())
	objects := append(buttons, widget.NewSeparator(), info)
	return container.New(fixedWidthLayout{width: 190}, container.NewPadded(container.NewVBox(objects...)))
}

func (a *App) connectionText() string {
	role := "desconocido"
	if a.cfg != nil {
		role = a.cfg.Role
	}
	if a.session.CurrentUser != "" {
		return fmt.Sprintf("%s\n%s\nRol: %s", a.session.CurrentUser, a.session.Version, role)
	}
	if a.cfg != nil {
		return a.cfg.Description()
	}
	return "Sin configuración"
}

func (a *App) buildFooterText() string {
	if a.lastRefresh.IsZero() {
		return "Sin actualizar"
	}
	return "Actualizado " + a.lastRefresh.Format("15:04:05")
}

func (a *App) updateFooter() {
	a.statusLabel.SetText(a.connectionText())
	a.refreshLabel.SetText(a.buildFooterText())
}

func (a *App) setPage(page string) {
	a.page = page
	a.root = a.buildRoot()
	a.window.SetContent(a.root)
	a.updateFooter()
}

func (a *App) renderPage() {
	if a.content == nil {
		return
	}
	var view fyne.CanvasObject
	switch a.page {
	case "Clientes":
		view = a.clientsView()
	case "Conductores":
		view = a.driversView()
	case "Vehículos":
		view = a.vehiclesView()
	case "Tarifas":
		view = a.tariffsView()
	case "Pagos":
		view = a.paymentsView()
	case "Informes":
		view = a.reportsView()
	case "Ajustes":
		view = a.settingsView()
	default:
		view = a.boardView()
	}
	a.content.Objects = []fyne.CanvasObject{view}
	a.content.Refresh()
}

func (a *App) loadData(ctx context.Context) error {
	trips, err := a.backend.ListTrips(ctx, store.TripFilter{})
	if err != nil {
		return err
	}
	clients, err := a.backend.ListClients(ctx, "", true)
	if err != nil {
		return err
	}
	drivers, err := a.backend.ListDrivers(ctx, "", true)
	if err != nil {
		return err
	}
	vehicles, err := a.backend.ListVehicles(ctx, "", true)
	if err != nil {
		return err
	}
	tariffs, err := a.backend.ListTariffs(ctx, true)
	if err != nil {
		return err
	}
	payments, err := a.backend.ListPayments(ctx, time.Time{}, time.Time{})
	if err != nil {
		return err
	}
	overview, err := a.backend.GetOverview(ctx)
	if err != nil {
		return err
	}
	session, err := a.backend.GetSessionInfo(ctx)
	if err != nil {
		return err
	}
	a.dataMu.Lock()
	a.trips = trips
	a.clients = clients
	a.drivers = drivers
	a.vehicles = vehicles
	a.tariffs = tariffs
	a.payments = payments
	a.overview = overview
	a.session = session
	a.lastRefresh = time.Now()
	a.dataMu.Unlock()
	return nil
}

func (a *App) refreshSync() {
	if err := a.loadData(context.Background()); err != nil {
		a.statusLabel.SetText("Error: " + err.Error())
		return
	}
	a.renderPage()
	a.updateFooter()
}

func (a *App) refreshAsync() {
	if !a.refreshing.CompareAndSwap(false, true) {
		return
	}
	a.loading.Show()
	a.statusLabel.SetText("Actualizando…")
	go func() {
		defer a.refreshing.Store(false)
		err := a.loadData(context.Background())
		fyne.Do(func() {
			a.loading.Hide()
			if err != nil {
				a.statusLabel.SetText("Error: " + err.Error())
				return
			}
			a.renderPage()
			a.updateFooter()
		})
	}()
}

func (a *App) setStatus(message string) {
	a.statusLabel.SetText(message)
}

func (a *App) showError(err error) {
	if err == nil {
		return
	}
	dialog.NewError(err, a.window).Show()
}

func (a *App) showInfo(title, message string) {
	dialog.NewInformation(title, message, a.window).Show()
}

// runAction ejecuta una operación de escritura sin bloquear la interfaz.
func (a *App) runAction(status string, fn func() error) {
	if !a.canWrite() {
		a.showInfo("Solo consulta", "La cuenta configurada no tiene permisos de escritura.")
		return
	}
	a.loading.Show()
	go func() {
		err := fn()
		fyne.Do(func() {
			a.loading.Hide()
			if err != nil {
				a.showError(err)
				return
			}
			if status != "" {
				a.setStatus(status)
			}
			a.refreshAsync()
		})
	}()
}

func (a *App) toggleTheme() {
	a.dark = !a.dark
	a.app.Preferences().SetBool("taxi.dark", a.dark)
	a.app.Settings().SetTheme(NewTaxiTheme(a.dark, a.accent))
	a.root = a.buildRoot()
	a.window.SetContent(a.root)
	a.updateFooter()
}

func (a *App) setAccent(accent Accent) {
	a.accent = accent
	a.app.Preferences().SetString("taxi.accent", string(accent))
	a.app.Settings().SetTheme(NewTaxiTheme(a.dark, a.accent))
	a.root = a.buildRoot()
	a.window.SetContent(a.root)
	a.updateFooter()
}

func (a *App) setAutoRefresh(enabled bool) {
	a.autoRefresh = enabled
	a.app.Preferences().SetBool("taxi.autorefresh", enabled)
}

func (a *App) filteredTrips() []store.TripRow {
	a.dataMu.RLock()
	defer a.dataMu.RUnlock()
	var out []store.TripRow
	for _, t := range a.trips {
		if matchesTrip(t, a.query) {
			out = append(out, t)
		}
	}
	return out
}

func (a *App) setTripCards(cards []*tripCardView) {
	a.cardsMu.Lock()
	a.cards = cards
	a.cardsMu.Unlock()
}
