package ui

import (
	"errors"
	"fmt"
	"strings"
)

func (a *App) menuPayments() error {
	for {
		fmt.Fprintln(a.out, "--- PAGOS ---")
		fmt.Fprintln(a.out, "  1) Listar viajes completados pendientes de cobro")
		if a.canWrite {
			fmt.Fprintln(a.out, "  2) Registrar pago de un viaje completado")
		}
		fmt.Fprintln(a.out, "  3) Consultar pagos registrados")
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
			if err := a.listUnpaidTrips(); err != nil && a.handleAction(err) {
				return ErrEOF
			}
		case "2":
			if !a.canWrite {
				fmt.Fprintln(a.out, "Acción no disponible en modo consulta.")
			} else if err := a.registerPayment(); err != nil && a.handleAction(err) {
				return ErrEOF
			}
		case "3":
			if err := a.listPayments(); err != nil && a.handleAction(err) {
				return ErrEOF
			}
		default:
			fmt.Fprintf(a.out, "Opción no válida: %q\n", op)
		}
		fmt.Fprintln(a.out)
	}
}

func (a *App) listUnpaidTrips() error {
	rows, err := a.store.UnpaidTrips(a.ctx)
	if err != nil {
		return err
	}
	fmt.Fprintln(a.out, "Viajes completados pendientes de cobro (vw_viajes_pendientes_cobro):")
	a.printTrips(rows)
	return nil
}

func (a *App) registerPayment() error {
	rows, err := a.store.UnpaidTrips(a.ctx)
	if err != nil {
		return err
	}
	a.printTrips(rows)
	if len(rows) == 0 {
		fmt.Fprintln(a.out, "No hay viajes completados pendientes de cobro.")
	}
	id, err := a.id("ID del viaje a pagar")
	if err != nil {
		return err
	}
	t, err := a.store.GetTrip(a.ctx, id)
	if err != nil {
		return err
	}
	a.printTripDetail(t)
	if t.Estado != "COMPLETADO" {
		fmt.Fprintf(a.out, "Aviso: el viaje está en estado %s; la base rechazará el pago.\n", t.Estado)
	}
	if t.IDPago.Valid {
		fmt.Fprintln(a.out, "Aviso: el viaje ya tiene pago; la base rechazará un segundo cobro.")
	}
	importe, err := a.amount("Importe cobrado (debe ser igual a la tarifa acordada)", t.Tarifa, true)
	if err != nil {
		return err
	}
	fmt.Fprintln(a.out, "Método de pago:")
	fmt.Fprintln(a.out, "  1) EFECTIVO")
	fmt.Fprintln(a.out, "  2) TARJETA")
	fmt.Fprintln(a.out, "  3) TRANSFERENCIA")
	op, err := a.readLine("Opción: ")
	if err != nil {
		return err
	}
	metodos := map[string]string{"1": "EFECTIVO", "2": "TARJETA", "3": "TRANSFERENCIA"}
	metodo, ok := metodos[strings.TrimSpace(op)]
	if !ok {
		return errors.New("método de pago inválido")
	}
	fmt.Fprintf(a.out, "Resumen: viaje #%d, importe %s, método %s.\n", id, money(importe), metodo)
	fmt.Fprintln(a.out, "No se solicitan ni almacenan datos de tarjeta; solo método e importe.")
	confirm, err := a.confirm("¿Registrar el pago único?", false)
	if err != nil {
		return err
	}
	if !confirm {
		return nil
	}
	if err := a.store.RegisterPayment(a.ctx, id, importe, metodo); err != nil {
		return err
	}
	fmt.Fprintln(a.out, "Pago registrado. El trigger marcó el viaje como pagado.")
	t, err = a.store.GetTrip(a.ctx, id)
	if err != nil {
		return err
	}
	a.printTripDetail(t)
	return nil
}

func (a *App) listPayments() error {
	desde, err := a.date("Fecha desde (AAAA-MM-DD, Enter = sin límite)", true)
	if err != nil {
		return err
	}
	hasta, err := a.date("Fecha hasta (AAAA-MM-DD, Enter = sin límite)", true)
	if err != nil {
		return err
	}
	if !desde.IsZero() && !hasta.IsZero() && hasta.Before(desde) {
		return errors.New("la fecha final no puede ser anterior a la inicial")
	}
	rows, err := a.store.ListPayments(a.ctx, desde, hasta)
	if err != nil {
		return err
	}
	a.printPayments(rows)
	return nil
}
