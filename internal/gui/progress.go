package gui

import (
	"fmt"
	"strings"
	"time"

	"taxicentral/internal/store"
)

// TripProgress describe el avance visual de un viaje. No usa GPS: es una
// estimación basada en la ventana planificada y las marcas de estado.
type TripProgress struct {
	Value  float64
	Label  string
	Detail string
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func remainingText(d time.Duration) string {
	if d < 0 {
		d = 0
	}
	switch {
	case d < time.Minute:
		return fmt.Sprintf("%ds", int(d.Seconds()))
	case d < time.Hour:
		return fmt.Sprintf("%dm", int(d.Minutes()))
	case d < 24*time.Hour:
		h := int(d.Hours())
		m := int(d.Minutes()) % 60
		return fmt.Sprintf("%dh %02dm", h, m)
	default:
		days := int(d.Hours() / 24)
		h := int(d.Hours()) % 24
		return fmt.Sprintf("%dd %dh", days, h)
	}
}

// EstimateTripProgress calcula una ETA visual para tarjetas y detalle.
func EstimateTripProgress(t store.TripRow, now time.Time) TripProgress {
	paid := t.IDPago.Valid || t.Pagado == 1
	switch t.Estado {
	case "SOLICITADO":
		return TripProgress{Value: 0.04, Label: "Pendiente de asignación",
			Detail: "Sin conductor ni vehículo asignados"}
	case "ASIGNADO":
		start := t.FechaSolicitud
		pickup := t.FechaSolicitada
		if now.Before(pickup) {
			total := pickup.Sub(start)
			v := 0.10
			if total > 0 {
				v = clamp01(float64(now.Sub(start)) / float64(total) * 0.90)
			}
			if v < 0.05 {
				v = 0.05
			}
			return TripProgress{Value: v,
				Label:  "Conductor asignado · llegada estimada en " + remainingText(pickup.Sub(now)),
				Detail: "ETA de llegada al punto de abordaje (no GPS)"}
		}
		return TripProgress{Value: 0.90, Label: "Conductor en sitio · listo para iniciar",
			Detail: "La hora solicitada ya pasó; falta confirmar el inicio"}
	case "EN_CURSO":
		start := t.FechaSolicitada
		if t.FechaInicio.Valid {
			start = t.FechaInicio.Time
		}
		end := start.Add(time.Duration(t.DuracionMin) * time.Minute)
		if now.Before(end) {
			total := end.Sub(start)
			v := 0.50
			if total > 0 {
				v = clamp01(float64(now.Sub(start)) / float64(total) * 0.96)
			}
			if v < 0.08 {
				v = 0.08
			}
			return TripProgress{Value: v,
				Label:  "En curso · fin estimado en " + remainingText(end.Sub(now)),
				Detail: "Progreso estimado del servicio (no GPS)"}
		}
		return TripProgress{Value: 0.97, Label: "Tiempo estimado agotado · finaliza el viaje",
			Detail: "La ventana estimada terminó; confirma la finalización"}
	case "COMPLETADO":
		if paid {
			return TripProgress{Value: 1.0, Label: "Pagado", Detail: "Cobro registrado"}
		}
		return TripProgress{Value: 0.94, Label: "Completado · pendiente de cobro",
			Detail: "El servicio terminó; registra el pago exacto"}
	case "CANCELADO":
		return TripProgress{Value: 0, Label: "Cancelado", Detail: "No genera cobro"}
	default:
		if paid {
			return TripProgress{Value: 1.0, Label: "Pagado"}
		}
		return TripProgress{Value: 0, Label: t.Estado}
	}
}

// FlowStage devuelve el índice del flujo para el indicador de pasos.
func FlowStage(t store.TripRow) int {
	if t.Estado == "CANCELADO" {
		return -1
	}
	if t.IDPago.Valid || t.Pagado == 1 {
		return 4
	}
	switch t.Estado {
	case "SOLICITADO":
		return 0
	case "ASIGNADO":
		return 1
	case "EN_CURSO":
		return 2
	case "COMPLETADO":
		return 3
	}
	return 0
}

func money(v float64) string { return fmt.Sprintf("$%.2f", v) }

func fmtDateTime(t time.Time) string {
	if t.IsZero() {
		return "-"
	}
	return t.Format("2006-01-02 15:04")
}

func fmtDate(t time.Time) string {
	if t.IsZero() {
		return "-"
	}
	return t.Format("2006-01-02")
}

func short(s string, n int) string {
	s = strings.TrimSpace(s)
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	if n <= 1 {
		return string(r[:n])
	}
	return string(r[:n-1]) + "…"
}

func yesNo(v int) string {
	if v == 1 {
		return "Sí"
	}
	return "No"
}

// tripSignature evita reconstruir el tablero si los datos no cambiaron.
func tripSignature(rows []store.TripRow) string {
	var b strings.Builder
	for _, t := range rows {
		fmt.Fprintf(&b, "%d|%s|%d|%d|%s|%s|%s|%d|", t.ID, t.Estado, t.IDConductor.Int64,
			t.IDVehiculo.Int64, t.Cliente, t.Placa, t.EstadoCobro, t.Pagado)
	}
	return b.String()
}

// matchesTrip aplica el filtro local del tablero.
func matchesTrip(t store.TripRow, query string) bool {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return true
	}
	haystack := strings.ToLower(strings.Join([]string{
		fmt.Sprint(t.ID), t.Cliente, t.TelefonoContacto, t.Origen, t.Destino,
		t.Conductor, t.Placa, t.Estado, t.EstadoCobro,
	}, " "))
	return strings.Contains(haystack, q)
}
