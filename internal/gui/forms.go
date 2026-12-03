package gui

import (
	"context"
	"fmt"
	"strconv"

	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"

	"taxicentral/internal/store"
	"taxicentral/internal/validation"
)

func (a *App) clientForm(existing *store.ClientRow) {
	name := widget.NewEntry()
	phone := widget.NewEntry()
	address := widget.NewEntry()
	title := "Nuevo cliente"
	if existing != nil {
		title = fmt.Sprintf("Editar cliente #%d", existing.ID)
		name.SetText(existing.Nombre)
		phone.SetText(existing.Telefono)
		address.SetText(existing.Direccion.String)
	}
	items := []*widget.FormItem{
		widget.NewFormItem("Nombre completo", name),
		widget.NewFormItem("Teléfono", phone),
		widget.NewFormItem("Dirección (opcional)", address),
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
		telefono, err := validation.ValidatePhone(phone.Text)
		if err != nil {
			a.showError(err)
			return
		}
		direccion, err := validation.MaxLen("la dirección", address.Text, 200)
		if err != nil {
			a.showError(err)
			return
		}
		a.runAction("Cliente guardado", func() error {
			if existing != nil {
				return a.backend.UpdateClient(context.Background(), existing.ID, nombre, telefono, direccion)
			}
			_, err := a.backend.CreateClient(context.Background(), nombre, telefono, direccion)
			return err
		})
	}, a.window)
}

func (a *App) driverForm(existing *store.DriverRow) {
	name := widget.NewEntry()
	phone := widget.NewEntry()
	license := widget.NewEntry()
	title := "Nuevo conductor"
	if existing != nil {
		title = fmt.Sprintf("Editar conductor #%d", existing.ID)
		name.SetText(existing.Nombre)
		phone.SetText(existing.Telefono)
		license.SetText(existing.Licencia)
	}
	items := []*widget.FormItem{
		widget.NewFormItem("Nombre completo", name),
		widget.NewFormItem("Teléfono", phone),
		widget.NewFormItem("Número de licencia", license),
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
		telefono, err := validation.ValidatePhone(phone.Text)
		if err != nil {
			a.showError(err)
			return
		}
		licencia, err := validation.RequiredText("la licencia", license.Text)
		if err != nil {
			a.showError(err)
			return
		}
		a.runAction("Conductor guardado", func() error {
			if existing != nil {
				return a.backend.UpdateDriver(context.Background(), existing.ID, nombre, telefono, licencia)
			}
			_, err := a.backend.CreateDriver(context.Background(), nombre, telefono, licencia)
			return err
		})
	}, a.window)
}

func (a *App) vehicleForm(existing *store.VehicleRow) {
	plate := widget.NewEntry()
	plate.SetPlaceHolder("Ej. ABC1234")
	brand := widget.NewEntry()
	model := widget.NewEntry()
	capacity := widget.NewEntry()
	title := "Nuevo vehículo"
	if existing != nil {
		title = fmt.Sprintf("Editar vehículo #%d", existing.ID)
		plate.SetText(existing.Placa)
		brand.SetText(existing.Marca)
		model.SetText(existing.Modelo)
		capacity.SetText(strconv.Itoa(existing.Capacidad))
	}
	items := []*widget.FormItem{
		widget.NewFormItem("Placa", plate),
		widget.NewFormItem("Marca", brand),
		widget.NewFormItem("Modelo", model),
		widget.NewFormItem("Capacidad (1–8)", capacity),
	}
	dialog.ShowForm(title, "Guardar", "Cancelar", items, func(ok bool) {
		if !ok {
			return
		}
		placa, err := validation.ValidatePlate(plate.Text)
		if err != nil {
			a.showError(err)
			return
		}
		marca, err := validation.RequiredText("la marca", brand.Text)
		if err != nil {
			a.showError(err)
			return
		}
		modelo, err := validation.RequiredText("el modelo", model.Text)
		if err != nil {
			a.showError(err)
			return
		}
		cap, err := strconv.Atoi(capacity.Text)
		if err != nil || cap < 1 || cap > 8 {
			a.showError(fmt.Errorf("la capacidad debe estar entre 1 y 8"))
			return
		}
		a.runAction("Vehículo guardado", func() error {
			if existing != nil {
				return a.backend.UpdateVehicle(context.Background(), existing.ID, placa, marca, modelo, cap)
			}
			_, err := a.backend.CreateVehicle(context.Background(), placa, marca, modelo, cap)
			return err
		})
	}, a.window)
}

func (a *App) retireDialog(kind string, id int64, name string) {
	reason := widget.NewEntry()
	reason.SetPlaceHolder("Motivo del retiro (obligatorio)")
	items := []*widget.FormItem{widget.NewFormItem("Motivo", reason)}
	dialog.ShowForm("Retirar "+kind+" · "+name, "Retirar", "Cancelar", items, func(ok bool) {
		if !ok {
			return
		}
		motivo, err := validation.RequiredText("el motivo", reason.Text)
		if err != nil {
			a.showError(err)
			return
		}
		a.runAction("Retiro registrado; historial conservado", func() error {
			switch kind {
			case "cliente":
				return a.backend.RetireClient(context.Background(), id, motivo)
			case "conductor":
				return a.backend.RetireDriver(context.Background(), id, motivo)
			case "vehículo":
				return a.backend.RetireVehicle(context.Background(), id, motivo)
			default:
				return fmt.Errorf("tipo de retiro desconocido")
			}
		})
	}, a.window)
}
