// Package validation contiene reglas de normalización compartidas por la
// interfaz. La base de datos vuelve a validar todo; esto solo mejora la
// experiencia de captura.
package validation

import (
	"errors"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var (
	nonDigits = regexp.MustCompile(`[^0-9]`)
	nonPlate  = regexp.MustCompile(`[^A-Za-z0-9]`)
)

// PhoneDigits deja solo dígitos.
func PhoneDigits(s string) string {
	return nonDigits.ReplaceAllString(strings.TrimSpace(s), "")
}

// ValidatePhone exige de 7 a 15 dígitos.
func ValidatePhone(s string) (string, error) {
	d := PhoneDigits(s)
	if len(d) < 7 || len(d) > 15 {
		return "", errors.New("el teléfono debe contener entre 7 y 15 dígitos")
	}
	return d, nil
}

// NormalizePlate replica la regla del sistema (referencia CDMX):
// mayúsculas y solo A-Z/0-9, de 5 a 8 caracteres.
func NormalizePlate(s string) string {
	return strings.ToUpper(nonPlate.ReplaceAllString(strings.TrimSpace(s), ""))
}

// ValidatePlate normaliza y valida una placa.
func ValidatePlate(s string) (string, error) {
	p := NormalizePlate(s)
	if len(p) < 5 || len(p) > 8 {
		return "", errors.New("la placa debe tener de 5 a 8 letras o números (ej. ABC1234)")
	}
	return p, nil
}

// RequiredText recorta y exige contenido.
func RequiredText(label, s string) (string, error) {
	v := strings.TrimSpace(s)
	if v == "" {
		return "", fmt.Errorf("%s es obligatorio", label)
	}
	return v, nil
}

// MaxLen valida longitud máxima.
func MaxLen(label, s string, max int) (string, error) {
	v := strings.TrimSpace(s)
	if len([]rune(v)) > max {
		return "", fmt.Errorf("%s no puede exceder %d caracteres", label, max)
	}
	return v, nil
}

// ParseDate acepta formatos habituales.
func ParseDate(s string) (time.Time, error) {
	s = strings.TrimSpace(s)
	for _, layout := range []string{"2006-01-02", "02/01/2006", "2006/01/02"} {
		if t, err := time.ParseInLocation(layout, s, time.Local); err == nil {
			return t, nil
		}
	}
	return time.Time{}, errors.New("fecha inválida; use AAAA-MM-DD o DD/MM/AAAA")
}

// ParseDateTime acepta fecha y hora en formatos habituales.
func ParseDateTime(s string) (time.Time, error) {
	s = strings.TrimSpace(s)
	for _, layout := range []string{
		"2006-01-02 15:04", "2006-01-02 15:04:05",
		"02/01/2006 15:04", "02/01/2006 15:04:05",
		"2006-01-02T15:04",
	} {
		if t, err := time.ParseInLocation(layout, s, time.Local); err == nil {
			return t, nil
		}
	}
	return time.Time{}, errors.New("fecha y hora inválidas; use AAAA-MM-DD HH:MM")
}

// FormatDateTime presenta una fecha legible.
func FormatDateTime(t time.Time) string {
	if t.IsZero() {
		return "-"
	}
	return t.Format("2006-01-02 15:04")
}

// FormatDate presenta una fecha legible.
func FormatDate(t time.Time) string {
	if t.IsZero() {
		return "-"
	}
	return t.Format("2006-01-02")
}

// ParseAmount convierte un importe no negativo con hasta dos decimales.
func ParseAmount(s string) (float64, error) {
	s = strings.TrimSpace(strings.ReplaceAll(s, ",", "."))
	if s == "" {
		return 0, errors.New("importe vacío")
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, errors.New("importe inválido")
	}
	if v < 0 {
		return 0, errors.New("el importe no puede ser negativo")
	}
	if v > 99999999.99 {
		return 0, errors.New("el importe excede el máximo permitido")
	}
	return math.Round(v*100) / 100, nil
}

// FormatAmount presenta un importe con dos decimales.
func FormatAmount(v float64) string {
	return fmt.Sprintf("%.2f", v)
}

// OptionalID interpreta un ID entero positivo; 0 significa "ninguno".
func OptionalID(s string) (int64, error) {
	s = strings.TrimSpace(s)
	if s == "" || s == "0" {
		return 0, nil
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil || n < 0 {
		return 0, errors.New("identificador inválido")
	}
	return n, nil
}
