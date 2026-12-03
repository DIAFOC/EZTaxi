// Package mysqlx traduce errores de MariaDB a mensajes comprensibles.
package mysqlx

import (
	"errors"
	"fmt"
	"strings"

	"github.com/go-sql-driver/mysql"
)

// Friendly convierte errores del driver/SQL en mensajes para el operador.
// Los mensajes SIGNAL propios de los procedimientos ya vienen en español.
func Friendly(err error) error {
	if err == nil {
		return nil
	}
	var me *mysql.MySQLError
	if !errors.As(err, &me) {
		return err
	}
	msg := strings.TrimSpace(me.Message)
	switch me.Number {
	case 1644: // SIGNAL SQLSTATE '45000'
		return errors.New(msg)
	case 1062:
		switch {
		case strings.Contains(msg, "uq_clientes_telefono"):
			return errors.New("Ya existe un cliente con ese teléfono.")
		case strings.Contains(msg, "uq_conductores_licencia"):
			return errors.New("Ya existe un conductor con esa licencia.")
		case strings.Contains(msg, "uq_vehiculos_placa_activa"):
			return errors.New("Ya existe un vehículo activo con esa placa.")
		case strings.Contains(msg, "uq_tarifas_nombre"):
			return errors.New("Ya existe una tarifa con ese nombre.")
		case strings.Contains(msg, "uq_pagos_viaje"):
			return errors.New("El viaje ya tiene un pago registrado.")
		default:
			return errors.New("Ya existe un registro con los mismos datos.")
		}
	case 1451:
		return errors.New("No se puede eliminar: existen registros relacionados.")
	case 1452:
		return errors.New("La operación hace referencia a un registro que no existe.")
	case 3819, 4025:
		if idx := strings.Index(msg, "CONSTRAINT"); idx >= 0 && len(msg) > idx+80 {
			msg = msg[idx : idx+80]
		}
		return fmt.Errorf("Los datos no cumplen una restricción de la base: %s", msg)
	case 1045:
		return errors.New("Acceso denegado a la base de datos. Verifique el usuario y la contraseña de aplicación.")
	case 1044, 1142, 1370:
		return errors.New("La cuenta de aplicación no tiene permiso para esa operación.")
	case 1049:
		return errors.New("No existe la base de datos configurada. Ejecute taxi-setup.")
	case 1146:
		return errors.New("Falta un objeto de base de datos. Ejecute taxi-setup para preparar el esquema.")
	case 2002, 2003:
		return errors.New("No se pudo conectar al servidor MariaDB. Verifique que el servicio esté activo y la configuración local.")
	case 1040:
		return errors.New("El servidor de base de datos rechazó la conexión: demasiadas conexiones.")
	case 1205:
		return errors.New("La operación esperó demasiado por un bloqueo; intente nuevamente.")
	case 1213:
		return errors.New("Se detectó un conflicto concurrente; la operación se revirtió.")
	default:
		return fmt.Errorf("Error de base de datos (%d): %s", me.Number, msg)
	}
}
