package config

import (
	"os"
	"path/filepath"
	"testing"
)

func clearEnv(t *testing.T) {
	t.Helper()
	for _, key := range []string{
		"TAXI_DB_HOST", "TAXI_DB_PORT", "TAXI_DB_SOCKET", "TAXI_DB_NAME",
		"TAXI_DB_USER", "TAXI_DB_PASSWORD", "TAXI_DB_PASSWORD_FILE",
		"TAXI_APP_ROLE", "TAXI_CONFIG",
	} {
		t.Setenv(key, "")
	}
}

func TestWriteAndLoad(t *testing.T) {
	clearEnv(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "config.env")
	if err := WriteFile(path, "taxi_operador", "secreto-de-prueba", RoleOperador,
		"127.0.0.1", 3306, "", "taxi_central"); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("permisos = %o, se esperaban 0600", info.Mode().Perm())
	}
	cfg, err := LoadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.User != "taxi_operador" || cfg.Password != "secreto-de-prueba" {
		t.Fatalf("configuración inesperada: %+v", cfg)
	}
	if !cfg.CanWrite() {
		t.Fatal("el rol operador debe permitir escritura")
	}
}

func TestMissingPassword(t *testing.T) {
	clearEnv(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "config.env")
	if err := os.WriteFile(path, []byte("TAXI_DB_USER=taxi_operador\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadFile(path); err == nil {
		t.Fatal("se esperaba error por contraseña ausente")
	}
}

func TestInvalidRole(t *testing.T) {
	clearEnv(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "config.env")
	content := "TAXI_DB_USER=taxi_operador\nTAXI_DB_PASSWORD=secreto-de-prueba\nTAXI_APP_ROLE=admin\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadFile(path); err == nil {
		t.Fatal("se esperaba error por rol inválido")
	}
}

func TestReadOnlyRole(t *testing.T) {
	clearEnv(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "consulta.env")
	if err := WriteFile(path, "taxi_consulta", "otro-secreto", RoleConsulta,
		"127.0.0.1", 3306, "", "taxi_central"); err != nil {
		t.Fatal(err)
	}
	cfg, err := LoadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.CanWrite() {
		t.Fatal("consulta no debe permitir escritura")
	}
}
