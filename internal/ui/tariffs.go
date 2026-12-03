package ui

import (
	"errors"
	"fmt"
)

func (a *App) menuTariffs() error {
	for {
		fmt.Fprintln(a.out, "--- TARIFAS DE REFERENCIA ---")
		fmt.Fprintln(a.out, "  1) Listar tarifas")
		if a.canWrite {
			fmt.Fprintln(a.out, "  2) Registrar tarifa")
			fmt.Fprintln(a.out, "  3) Actualizar tarifa")
		}
		fmt.Fprintln(a.out, "  0) Volver")
		op, err := a.readLine("Opción: ")
		if err != nil {
			if errors.Is(err, ErrEOF) {
				return ErrEOF
			}
			return err
		}
		switch op {
		case "0", "":
			if op == "" {
				continue
			}
			return nil
		case "1":
			rows, err := a.store.ListTariffs(a.ctx, true)
			if err != nil {
				handleErr := err
				if a.handleAction(handleErr) {
					return ErrEOF
				}
			} else {
				a.printTariffs(rows)
			}
		case "2":
			if !a.canWrite {
				fmt.Fprintln(a.out, "Acción no disponible en modo consulta.")
			} else if err := a.createTariff(); err != nil && a.handleAction(err) {
				return ErrEOF
			}
		case "3":
			if !a.canWrite {
				fmt.Fprintln(a.out, "Acción no disponible en modo consulta.")
			} else if err := a.updateTariff(); err != nil && a.handleAction(err) {
				return ErrEOF
			}
		default:
			fmt.Fprintf(a.out, "Opción no válida: %q\n", op)
		}
		fmt.Fprintln(a.out)
	}
}

func (a *App) createTariff() error {
	nombre, err := a.requiredText("Nombre de la tarifa: ")
	if err != nil {
		return err
	}
	monto, err := a.amount("Monto de referencia en MXN", 0, false)
	if err != nil {
		return err
	}
	ok, err := a.confirm(fmt.Sprintf("¿Registrar tarifa %q por %s?", nombre, money(monto)), true)
	if err != nil {
		return err
	}
	if !ok {
		return nil
	}
	id, err := a.store.CreateTariff(a.ctx, nombre, monto)
	if err != nil {
		return err
	}
	fmt.Fprintf(a.out, "Tarifa registrada con ID %d. Los viajes ya registrados conservan su importe.\n", id)
	return nil
}

func (a *App) updateTariff() error {
	rows, err := a.store.ListTariffs(a.ctx, true)
	if err != nil {
		return err
	}
	a.printTariffs(rows)
	if len(rows) == 0 {
		return errors.New("no hay tarifas registradas")
	}
	id, err := a.id("ID de tarifa a actualizar")
	if err != nil {
		return err
	}
	t, err := a.store.GetTariff(a.ctx, id)
	if err != nil {
		return err
	}
	nombre, err := a.textDefault("Nombre", t.Nombre)
	if err != nil {
		return err
	}
	monto, err := a.amount("Monto de referencia en MXN", t.Monto, true)
	if err != nil {
		return err
	}
	activa := t.Activa == 1
	activa, err = a.confirm("¿Tarifa activa?", activa)
	if err != nil {
		return err
	}
	ok, err := a.confirm("¿Guardar cambios de la tarifa?", true)
	if err != nil {
		return err
	}
	if !ok {
		return nil
	}
	if err := a.store.UpdateTariff(a.ctx, id, nombre, monto, activa); err != nil {
		return err
	}
	fmt.Fprintln(a.out, "Tarifa actualizada. Los viajes históricos mantienen la tarifa acordada original.")
	return nil
}
