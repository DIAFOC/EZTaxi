// Package config carga la configuración local de conexión.
// Las contraseñas nunca se incluyen en el repositorio ni se imprimen.
package config

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"
)

const (
	RoleOperador = "operador"
	RoleConsulta = "consulta"
)

// Config es la configuración efectiva de conexión de la aplicación.
type Config struct {
	Host       string
	Port       int
	Socket     string
	Database   string
	User       string
	Password   string
	Role       string
	ConfigPath string
}

// DefaultPath devuelve la ruta estándar del archivo de configuración local.
func DefaultPath() string {
	if xdg := strings.TrimSpace(os.Getenv("XDG_CONFIG_HOME")); xdg != "" {
		return filepath.Join(xdg, "taxi-central", "config.env")
	}
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return "config.env"
	}
	return filepath.Join(home, ".config", "taxi-central", "config.env")
}

// LoadFile carga la configuración desde archivo y variables de entorno.
// Si path está vacío usa TAXI_CONFIG o la ruta estándar. Un archivo
// explícito ausente es un error; la ruta estándar ausente no lo es.
func LoadFile(path string) (*Config, error) {
	explicit := strings.TrimSpace(path) != ""
	if strings.TrimSpace(path) == "" {
		path = strings.TrimSpace(os.Getenv("TAXI_CONFIG"))
	}
	if strings.TrimSpace(path) == "" {
		path = DefaultPath()
	}

	values := map[string]string{}
	if data, err := os.ReadFile(path); err == nil {
		parsed, perr := parseEnvFile(string(data))
		if perr != nil {
			return nil, fmt.Errorf("configuración %s: %w", path, perr)
		}
		values = parsed
	} else if explicit || !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("no se pudo leer la configuración %s: %w", path, err)
	}

	get := func(key, fallback string) string {
		if v, ok := os.LookupEnv(key); ok && strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
		if v, ok := values[key]; ok && strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
		return fallback
	}

	cfg := &Config{
		Host:       get("TAXI_DB_HOST", "127.0.0.1"),
		Socket:     get("TAXI_DB_SOCKET", ""),
		Database:   get("TAXI_DB_NAME", "taxi_central"),
		User:       get("TAXI_DB_USER", "taxi_operador"),
		Password:   get("TAXI_DB_PASSWORD", ""),
		Role:       strings.ToLower(get("TAXI_APP_ROLE", RoleOperador)),
		ConfigPath: path,
	}

	portStr := get("TAXI_DB_PORT", "3306")
	port, err := strconv.Atoi(portStr)
	if err != nil || port < 1 || port > 65535 {
		return nil, fmt.Errorf("TAXI_DB_PORT inválido: %q", portStr)
	}
	cfg.Port = port

	if pwFile := get("TAXI_DB_PASSWORD_FILE", ""); cfg.Password == "" && pwFile != "" {
		data, err := os.ReadFile(pwFile)
		if err != nil {
			return nil, fmt.Errorf("no se pudo leer TAXI_DB_PASSWORD_FILE: %w", err)
		}
		cfg.Password = strings.TrimSpace(string(data))
	}
	if cfg.Password == "" {
		return nil, fmt.Errorf("falta la contraseña de base de datos. Ejecute taxi-setup o defina TAXI_DB_PASSWORD/TAXI_DB_PASSWORD_FILE")
	}
	if strings.ContainsAny(cfg.Password, "\r\n") {
		return nil, errors.New("la contraseña de base de datos contiene saltos de línea")
	}
	if cfg.Database == "" || cfg.User == "" {
		return nil, errors.New("TAXI_DB_NAME y TAXI_DB_USER son obligatorios")
	}
	if cfg.Role == "readonly" || cfg.Role == "lectura" {
		cfg.Role = RoleConsulta
	}
	if cfg.Role != RoleOperador && cfg.Role != RoleConsulta {
		return nil, fmt.Errorf("TAXI_APP_ROLE debe ser %q o %q", RoleOperador, RoleConsulta)
	}
	return cfg, nil
}

// MySQLConfig construye la configuración del driver sin exponer la
// contraseña en mensajes o logs.
func (c *Config) MySQLConfig() *mysql.Config {
	mc := mysql.NewConfig()
	mc.User = c.User
	mc.Passwd = c.Password
	mc.DBName = c.Database
	mc.ParseTime = true
	mc.Loc = time.Local
	mc.Timeout = 5 * time.Second
	mc.ReadTimeout = 15 * time.Second
	mc.WriteTimeout = 15 * time.Second
	mc.Collation = "utf8mb4_unicode_ci"
	mc.Params = map[string]string{"charset": "utf8mb4"}
	if c.Socket != "" {
		mc.Net = "unix"
		mc.Addr = c.Socket
	} else {
		mc.Net = "tcp"
		mc.Addr = fmt.Sprintf("%s:%d", c.Host, c.Port)
	}
	return mc
}

// CanWrite indica si el rol configurado permite operaciones de escritura.
func (c *Config) CanWrite() bool {
	return c.Role == RoleOperador
}

// Description devuelve una descripción segura para mostrar en pantalla.
func (c *Config) Description() string {
	where := fmt.Sprintf("%s:%d", c.Host, c.Port)
	if c.Socket != "" {
		where = "socket local"
	}
	return fmt.Sprintf("%s en %s, base %s, rol %s", c.User, where, c.Database, c.Role)
}

// WriteFile escribe un archivo de configuración con permisos 0600.
// Nunca escribe credenciales en el repositorio por sí mismo.
func WriteFile(path, user, password, role, host string, port int, socket, database string) error {
	if strings.ContainsAny(password, "\r\n") {
		return errors.New("contraseña con salto de línea")
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("crear directorio de configuración: %w", err)
	}
	content := fmt.Sprintf(`# Configuración local generada por taxi-setup.
# No versionar este archivo. Contiene una contraseña de aplicación.
TAXI_DB_HOST=%s
TAXI_DB_PORT=%d
TAXI_DB_NAME=%s
TAXI_DB_USER=%s
TAXI_DB_PASSWORD=%s
TAXI_APP_ROLE=%s
`, host, port, database, user, password, role)
	if socket != "" {
		content += fmt.Sprintf("TAXI_DB_SOCKET=%s\n", socket)
	}
	tmp, err := os.CreateTemp(dir, ".config-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return err
	}
	if _, err := tmp.WriteString(content); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpName, path); err != nil {
		return err
	}
	return nil
}

func parseEnvFile(data string) (map[string]string, error) {
	out := map[string]string{}
	scanner := bufio.NewScanner(strings.NewReader(data))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimPrefix(line, "export ")
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			return nil, fmt.Errorf("línea sin formato KEY=VALUE: %q", line)
		}
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		if len(value) >= 2 {
			if (value[0] == '"' && value[len(value)-1] == '"') ||
				(value[0] == '\'' && value[len(value)-1] == '\'') {
				value = value[1 : len(value)-1]
			}
		}
		if key == "" {
			return nil, errors.New("clave vacía en archivo de configuración")
		}
		out[key] = value
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return out, nil
}
