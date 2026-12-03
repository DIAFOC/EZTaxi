package ui

import (
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"taxicentral/internal/validation"
)

// ErrEOF indica que la entrada estándar terminó; se trata como salida limpia.
var ErrEOF = errors.New("fin de entrada")

// ErrCancel representa una captura cancelada con Enter.
var ErrCancel = errors.New("operación cancelada")

func (a *App) readLine(prompt string) (string, error) {
	if _, err := fmt.Fprint(a.out, prompt); err != nil {
		return "", err
	}
	line, err := a.reader.ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return "", err
	}
	line = strings.TrimSpace(strings.TrimRight(line, "\r\n"))
	if err != nil && line == "" {
		return "", ErrEOF
	}
	return line, nil
}

func (a *App) text(prompt string) (string, error) {
	return a.readLine(prompt)
}

func (a *App) requiredText(prompt string) (string, error) {
	v, err := a.readLine(prompt)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(v) == "" {
		return "", ErrCancel
	}
	return strings.TrimSpace(v), nil
}

func (a *App) confirm(prompt string, defaultValue bool) (bool, error) {
	def := "s/N"
	if defaultValue {
		def = "S/n"
	}
	v, err := a.readLine(fmt.Sprintf("%s [%s]: ", prompt, def))
	if err != nil {
		return false, err
	}
	if v == "" {
		return defaultValue, nil
	}
	switch strings.ToLower(v) {
	case "s", "si", "sí", "y", "yes":
		return true, nil
	case "n", "no":
		return false, nil
	default:
		return false, fmt.Errorf("respuesta inválida; escriba s o n")
	}
}

func (a *App) integer(prompt string, defaultValue int) (int, error) {
	v, err := a.readLine(fmt.Sprintf("%s [%d]: ", prompt, defaultValue))
	if err != nil {
		return 0, err
	}
	if v == "" {
		return defaultValue, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return 0, fmt.Errorf("número inválido: %q", v)
	}
	return n, nil
}

func (a *App) amount(prompt string, defaultValue float64, hasDefault bool) (float64, error) {
	suffix := ""
	if hasDefault {
		suffix = fmt.Sprintf(" [%.2f]", defaultValue)
	}
	v, err := a.readLine(prompt + suffix + ": ")
	if err != nil {
		return 0, err
	}
	if v == "" {
		if hasDefault {
			return defaultValue, nil
		}
		return 0, ErrCancel
	}
	return validation.ParseAmount(v)
}

func (a *App) date(prompt string, optional bool) (time.Time, error) {
	v, err := a.readLine(prompt + ": ")
	if err != nil {
		return time.Time{}, err
	}
	if strings.TrimSpace(v) == "" {
		if optional {
			return time.Time{}, nil
		}
		return time.Time{}, ErrCancel
	}
	return validation.ParseDate(v)
}

func (a *App) dateTime(prompt string, optional bool) (time.Time, error) {
	v, err := a.readLine(prompt + ": ")
	if err != nil {
		return time.Time{}, err
	}
	if strings.TrimSpace(v) == "" {
		if optional {
			return time.Time{}, nil
		}
		return time.Time{}, ErrCancel
	}
	return validation.ParseDateTime(v)
}

func (a *App) id(prompt string) (int64, error) {
	v, err := a.readLine(prompt + ": ")
	if err != nil {
		return 0, err
	}
	if strings.TrimSpace(v) == "" {
		return 0, ErrCancel
	}
	id, err := strconv.ParseInt(strings.TrimSpace(v), 10, 64)
	if err != nil || id <= 0 {
		return 0, fmt.Errorf("identificador inválido: %q", v)
	}
	return id, nil
}
