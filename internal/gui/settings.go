package gui

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func (a *App) settingsView() fyne.CanvasObject {
	darkCheck := widget.NewCheck("Tema oscuro", func(v bool) {
		a.dark = v
		a.app.Preferences().SetBool("taxi.dark", v)
		a.app.Settings().SetTheme(NewTaxiTheme(a.dark, a.accent))
		a.root = a.buildRoot()
		a.window.SetContent(a.root)
	})
	darkCheck.SetChecked(a.dark)

	accentSelect := widget.NewRadioGroup([]string{"CDMX · blanco con rosa mexicano", "Nueva York · amarillo con dominó"}, nil)
	if a.accent == AccentNY {
		accentSelect.SetSelected("Nueva York · amarillo con dominó")
	} else {
		accentSelect.SetSelected("CDMX · blanco con rosa mexicano")
	}
	accentSelect.OnChanged = func(value string) {
		if value == "Nueva York · amarillo con dominó" {
			a.setAccent(AccentNY)
		} else {
			a.setAccent(AccentCDMX)
		}
	}

	auto := widget.NewCheck("Actualizar el tablero cada 15 segundos", func(v bool) { a.setAutoRefresh(v) })
	auto.SetChecked(a.autoRefresh)

	role := "operador"
	if a.cfg != nil {
		role = a.cfg.Role
	}
	account := "Sin datos de sesión"
	if a.session.CurrentUser != "" {
		account = fmt.Sprintf("%s · %s · rol %s", a.session.CurrentUser, a.session.Version, role)
	} else if a.cfg != nil {
		account = a.cfg.Description()
	}
	return container.NewVScroll(container.NewVBox(
		widget.NewLabel("Ajustes de la aplicación"),
		newMutedLabel(account),
		newMutedLabel("La aplicación usa la cuenta limitada de aplicación; nunca root."),
		darkCheck,
		widget.NewLabel("Identidad visual"),
		accentSelect,
		auto,
		newMutedLabel("La barra de llegada/progreso es una estimación visual basada en la ventana planificada de 60 minutos; no es seguimiento GPS."),
		newMutedLabel("Los cambios de tema y acento se guardan como preferencias locales de Fyne."),
	))
}
