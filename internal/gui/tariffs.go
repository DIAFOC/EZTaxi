package gui

import (
	"context"
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"

	"taxicentral/internal/store"
	"taxicentral/internal/validation"
)

func (a *App) tariffsView() fyne.CanvasObject {
	list := widget.NewList(func() int { return len(a.tariffs) },
		func() fyne.CanvasObject { return recordListTemplate() },
		func(id widget.ListItemID, obj fyne.CanvasObject) {
			if id < 0 || id >= len(a.tariffs) {
				return
			}
			t := a.tariffs[id]
			c := obj.(*fyne.Container)
			var actions []fyne.CanvasObject
			if a.canWrite() {
				actions = append(actions, newActionButton("Editar", widget.MediumImportance, func() { a.tariffForm(&t) }))
			}
			estado := "Activa"
			if t.Activa == 0 {
				estado = "Inactiva"
			}
			c.Objects = []fyne.CanvasObject{recordCard(
				fmt.Sprintf("#%d · %s", t.ID, t.Nombre), money(t.Monto),
				[]string{estado, "Los viajes históricos conservan su tarifa acordada."}, actions...)}
			c.Refresh()
		})
	list.HideSeparators = true
	top := container.NewHBox(widget.NewLabel("Tarifas de referencia"))
	if a.canWrite() {
		top.Add(newActionButton("Nueva tarifa", widget.HighImportance, func() { a.tariffForm(nil) }))
	}
	return container.NewBorder(top, nil, nil, nil, list)
}

func (a *App) tariffForm(existing *store.TariffRow) {
	name := widget.NewEntry()
	amount := widget.NewEntry()
	active := widget.NewCheck("Tarifa activa", nil)
	title := "Nueva tarifa"
	if existing != nil {
		title = fmt.Sprintf("Editar tarifa #%d", existing.ID)
		name.SetText(existing.Nombre)
		amount.SetText(fmt.Sprintf("%.2f", existing.Monto))
		active.SetChecked(existing.Activa == 1)
	} else {
		active.SetChecked(true)
	}
	items := []*widget.FormItem{
		widget.NewFormItem("Nombre", name),
		widget.NewFormItem("Monto MXN", amount),
		widget.NewFormItem("Estado", active),
	}
	dialog.ShowForm(title, "Guardar", "Cancelar", items, func(ok bool) {
		if !ok {
			return
		}
		nombre, err := validation.RequiredText("el nombre", name.Text)
		if err != nil {
			a.showError(err)
			return
		}
		monto, err := validation.ParseAmount(amount.Text)
		if err != nil {
			a.showError(err)
			return
		}
		a.runAction("Tarifa guardada", func() error {
			if existing != nil {
				return a.backend.UpdateTariff(context.Background(), existing.ID, nombre, monto, active.Checked)
			}
			_, err := a.backend.CreateTariff(context.Background(), nombre, monto)
			return err
		})
	}, a.window)
}
