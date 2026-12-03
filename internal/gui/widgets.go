package gui

import (
	"fmt"
	"image/color"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"taxicentral/internal/store"
)

// fixedWidthLayout mantiene columnas legibles en el tablero, con scroll
// horizontal cuando la ventana es estrecha.
type fixedWidthLayout struct{ width float32 }

type fixedHeightLayout struct{ height float32 }

func (l fixedHeightLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	for _, obj := range objects {
		obj.Move(fyne.NewPos(0, 0))
		obj.Resize(fyne.NewSize(size.Width, l.height))
	}
}

func (l fixedHeightLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	var w float32
	for _, obj := range objects {
		if obj.MinSize().Width > w {
			w = obj.MinSize().Width
		}
	}
	return fyne.NewSize(w, l.height)
}

func (l fixedWidthLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	for _, obj := range objects {
		obj.Move(fyne.NewPos(0, 0))
		obj.Resize(fyne.NewSize(l.width, size.Height))
	}
}

func (l fixedWidthLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	var h float32
	for _, obj := range objects {
		if obj.MinSize().Height > h {
			h = obj.MinSize().Height
		}
	}
	return fyne.NewSize(l.width, h)
}

func currentColor(name fyne.ThemeColorName) color.Color {
	v := fyne.CurrentApp().Settings().ThemeVariant()
	return fyne.CurrentApp().Settings().Theme().Color(name, v)
}

func newPanel(content fyne.CanvasObject) fyne.CanvasObject {
	bg := &canvas.Rectangle{
		FillColor:    currentColor(theme.ColorNameHeaderBackground),
		CornerRadius: 14,
	}
	return container.NewStack(bg, container.NewPadded(content))
}

func contrastText(c color.Color) color.Color {
	r, g, b, _ := c.RGBA()
	// Luminancia aproximada para elegir texto oscuro/claro.
	lum := (0.299*float64(r) + 0.587*float64(g) + 0.114*float64(b)) / 65535
	if lum > 0.58 {
		return color.NRGBA{R: 0x16, G: 0x23, B: 0x34, A: 0xff}
	}
	return color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
}

func newPill(text string, c color.Color) fyne.CanvasObject {
	t := canvas.NewText(text, contrastText(c))
	t.TextSize = 12
	t.TextStyle.Bold = true
	bg := &canvas.Rectangle{FillColor: c, CornerRadius: 12}
	return container.NewStack(bg, container.NewPadded(t))
}

func newMutedLabel(text string) *widget.Label {
	l := widget.NewLabel(text)
	l.SizeName = theme.SizeNameCaptionText
	l.Wrapping = fyne.TextWrapWord
	return l
}

func newActionButton(text string, importance widget.Importance, fn func()) *widget.Button {
	b := widget.NewButton(text, fn)
	b.Importance = importance
	return b
}

func newEmptyState(text string) fyne.CanvasObject {
	return container.NewCenter(newMutedLabel(text))
}

// recordCard es una tarjeta genérica para catálogos.
func recordCard(title, subtitle string, details []string, actions ...fyne.CanvasObject) fyne.CanvasObject {
	titleLabel := widget.NewLabel(short(title, 60))
	titleLabel.TextStyle.Bold = true
	objects := []fyne.CanvasObject{titleLabel}
	if subtitle != "" {
		objects = append(objects, newMutedLabel(subtitle))
	}
	for _, d := range details {
		if d != "" {
			objects = append(objects, newMutedLabel(d))
		}
	}
	if len(actions) > 0 {
		objects = append(objects, container.NewGridWithColumns(len(actions), actions...))
	}
	return newPanel(container.NewVBox(objects...))
}

// tripCardView conserva los widgets que cambian con el reloj.
type tripCardView struct {
	trip     store.TripRow
	progress *widget.ProgressBar
	eta      *canvas.Text
	root     fyne.CanvasObject
}

func (v *tripCardView) update(now time.Time) {
	p := EstimateTripProgress(v.trip, now)
	v.progress.SetValue(p.Value)
	v.eta.Text = p.Label
	v.eta.Refresh()
}

// newTripCard dibuja una tarjeta de viaje con su ETA y acciones válidas.
func newTripCard(t store.TripRow, a *App) *tripCardView {
	cliente := t.Cliente
	if cliente == "OCASIONAL" {
		cliente = "Ocasional · " + t.TelefonoContacto
	}
	title := widget.NewLabel(fmt.Sprintf("#%d · %s", t.ID, short(cliente, 32)))
	title.TextStyle.Bold = true
	route := newMutedLabel(short(t.Origen+" → "+t.Destino, 55))

	statePill := newPill(t.Estado, EstadoColor(t.Estado))
	pills := []fyne.CanvasObject{statePill}
	if t.Estado == "COMPLETADO" || t.IDPago.Valid || t.Pagado == 1 {
		pills = append(pills, newPill(t.EstadoCobro, CobroColor(t.EstadoCobro)))
	}
	pillRow := container.NewHBox(pills...)

	resources := newMutedLabel(fmt.Sprintf("%s · %s · %s · %d pax",
		short(t.Conductor, 26), t.Placa, money(t.Tarifa), t.Pasajeros))

	progress := widget.NewProgressBar()
	p := EstimateTripProgress(t, timeNow())
	progress.SetValue(p.Value)
	eta := canvas.NewText(p.Label, currentColor(theme.ColorNameForeground))
	eta.TextSize = 12

	var actions []fyne.CanvasObject
	if !a.canWrite() {
		actions = append(actions, newActionButton("Detalle", widget.MediumImportance, func() { a.showTripDetail(t) }))
	} else {
		switch t.Estado {
		case "SOLICITADO":
			actions = append(actions,
				newActionButton("Asignar", widget.HighImportance, func() { a.openAssignDialog(t) }),
				newActionButton("Cancelar", widget.DangerImportance, func() { a.confirmCancelTrip(t) }),
				newActionButton("Detalle", widget.MediumImportance, func() { a.showTripDetail(t) }),
			)
		case "ASIGNADO":
			actions = append(actions,
				newActionButton("Iniciar", widget.SuccessImportance, func() { a.transitionTrip(t, "EN_CURSO") }),
				newActionButton("Cancelar", widget.DangerImportance, func() { a.confirmCancelTrip(t) }),
				newActionButton("Detalle", widget.MediumImportance, func() { a.showTripDetail(t) }),
			)
		case "EN_CURSO":
			actions = append(actions,
				newActionButton("Completar", widget.SuccessImportance, func() { a.transitionTrip(t, "COMPLETADO") }),
				newActionButton("Cancelar", widget.DangerImportance, func() { a.confirmCancelTrip(t) }),
				newActionButton("Detalle", widget.MediumImportance, func() { a.showTripDetail(t) }),
			)
		case "COMPLETADO":
			if !t.IDPago.Valid && t.Pagado == 0 {
				actions = append(actions,
					newActionButton("Cobrar", widget.HighImportance, func() { a.openPaymentDialog(t) }),
				)
			}
			actions = append(actions, newActionButton("Detalle", widget.MediumImportance, func() { a.showTripDetail(t) }))
		default:
			actions = append(actions, newActionButton("Detalle", widget.MediumImportance, func() { a.showTripDetail(t) }))
		}
	}

	content := container.NewVBox(title, route, pillRow, resources, progress, eta,
		container.NewGridWithColumns(len(actions), actions...))
	return &tripCardView{trip: t, progress: progress, eta: eta, root: newPanel(content)}
}

// statCard resume una métrica del panel principal.
func statCard(title, value, note string, c color.Color) fyne.CanvasObject {
	v := canvas.NewText(value, c)
	v.TextSize = 28
	v.TextStyle.Bold = true
	return newPanel(container.NewVBox(
		newMutedLabel(title), v, newMutedLabel(note)))
}

// timelineRow muestra el flujo del viaje de forma compacta.
func timelineRow(t store.TripRow) fyne.CanvasObject {
	stage := FlowStage(t)
	labels := []string{"Solicitud", "Asignación", "En curso", "Completado", "Pagado"}
	var cells []fyne.CanvasObject
	for i, label := range labels {
		text := "○ " + label
		c := currentColor(theme.ColorNamePlaceHolder)
		if stage >= 0 && i <= stage {
			text = "● " + label
			c = EstadoColor("EN_CURSO")
		}
		txt := canvas.NewText(text, c)
		txt.TextSize = 11
		cells = append(cells, txt)
	}
	return container.NewHBox(cells...)
}

func timeNow() time.Time { return time.Now() }

func tripListTemplate(a *App) fyne.CanvasObject {
	return newTripCard(store.TripRow{Estado: "SOLICITADO", Conductor: "SIN ASIGNAR",
		Placa: "SIN ASIGNAR", Vehiculo: "SIN ASIGNAR", DuracionMin: 60}, a).root
}

func recordListTemplate() fyne.CanvasObject {
	return recordCard("Elemento", "Subtítulo", []string{"Detalle 1", "Detalle 2"},
		widget.NewButton("Acción", nil))
}

func fold(haystack, needle string) bool {
	return strings.Contains(strings.ToLower(haystack), strings.ToLower(strings.TrimSpace(needle)))
}
