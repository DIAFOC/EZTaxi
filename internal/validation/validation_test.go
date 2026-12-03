package validation

import (
	"testing"
	"time"
)

func TestPhone(t *testing.T) {
	got, err := ValidatePhone("+52 (55) 1234-5678")
	if err != nil {
		t.Fatal(err)
	}
	if got != "525512345678" {
		t.Fatalf("teléfono normalizado = %q", got)
	}
	if _, err := ValidatePhone("12-34"); err == nil {
		t.Fatal("se esperaba rechazo de teléfono corto")
	}
}

func TestPlate(t *testing.T) {
	got, err := ValidatePlate("abc-1234")
	if err != nil {
		t.Fatal(err)
	}
	if got != "ABC1234" {
		t.Fatalf("placa normalizada = %q", got)
	}
	if _, err := ValidatePlate("A1"); err == nil {
		t.Fatal("se esperaba rechazo de placa corta")
	}
}

func TestAmounts(t *testing.T) {
	got, err := ParseAmount("1234.5")
	if err != nil {
		t.Fatal(err)
	}
	if got != 1234.5 {
		t.Fatalf("importe = %v", got)
	}
	if _, err := ParseAmount("-1"); err == nil {
		t.Fatal("se esperaba rechazo de importe negativo")
	}
	if _, err := ParseAmount("abc"); err == nil {
		t.Fatal("se esperaba rechazo de importe no numérico")
	}
}

func TestDates(t *testing.T) {
	d, err := ParseDate("23/11/2026")
	if err != nil {
		t.Fatal(err)
	}
	if d.Format("2006-01-02") != "2026-11-23" {
		t.Fatalf("fecha = %v", d)
	}
	dt, err := ParseDateTime("2026-11-23 16:30")
	if err != nil {
		t.Fatal(err)
	}
	if !dt.Equal(time.Date(2026, 11, 23, 16, 30, 0, 0, time.Local)) {
		t.Fatalf("fecha/hora = %v", dt)
	}
}
