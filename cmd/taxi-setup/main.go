// taxi-setup prepara la base de datos como cuenta administradora.
// NO es la aplicación: la aplicación se conecta después con una cuenta
// de privilegios mínimos generada por este programa.
package main

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"

	"taxicentral/internal/config"
	"taxicentral/internal/mysqlx"
	"taxicentral/internal/sqlutil"
)

const dbName = "taxi_central"

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "Error de preparación:", err)
		os.Exit(1)
	}
}

func run() error {
	var (
		sqlDir        = flag.String("sql-dir", "db", "directorio con los scripts SQL")
		host          = flag.String("host", "127.0.0.1", "host del servidor MariaDB")
		port          = flag.Int("port", 3306, "puerto del servidor MariaDB")
		socket        = flag.String("socket", "", "socket Unix (si se indica, ignora host/puerto)")
		adminUser     = flag.String("admin-user", "root", "cuenta administradora solo para preparar la base")
		adminPassFile = flag.String("admin-password-file", "", "archivo con la contraseña administradora (mejor que argumento)")
		reset         = flag.Bool("reset", false, "elimina la base taxi_central y la reconstruye")
		seed          = flag.Bool("seed", true, "carga datos ficticios de demostración")
		configOut     = flag.String("config-out", config.DefaultPath(), "ruta del archivo de configuración del operador")
		readOut       = flag.String("config-readout", "", "ruta de configuración de solo consulta (por defecto consulta.env)")
		appHost       = flag.String("app-host", "%", "host permitido para las cuentas de aplicación (localhost o %)")
		wait          = flag.Duration("wait", 30*time.Second, "espera máxima a que MariaDB esté disponible")
	)
	flag.Parse()

	if *sqlDir == "" {
		return errors.New("--sql-dir es obligatorio")
	}
	if *port < 1 || *port > 65535 {
		return errors.New("puerto inválido")
	}
	if !regexp.MustCompile(`^[A-Za-z0-9_.:%-]+$`).MatchString(*appHost) {
		return errors.New("--app-host contiene caracteres no permitidos")
	}
	if *readOut == "" {
		*readOut = filepath.Join(filepath.Dir(*configOut), "consulta.env")
	}

	adminPassword := strings.TrimSpace(os.Getenv("TAXI_DB_ADMIN_PASSWORD"))
	if *adminPassFile != "" {
		data, err := os.ReadFile(*adminPassFile)
		if err != nil {
			return fmt.Errorf("leer contraseña administradora: %w", err)
		}
		adminPassword = strings.TrimSpace(string(data))
	}

	appPassword, err := passwordFromEnv("TAXI_APP_PASSWORD")
	if err != nil {
		return err
	}
	readPassword, err := passwordFromEnv("TAXI_READ_PASSWORD")
	if err != nil {
		return err
	}
	if appPassword == "" {
		appPassword = randomPassword()
	}
	if readPassword == "" {
		readPassword = randomPassword()
	}
	if appPassword == readPassword {
		return errors.New("las contraseñas de operador y consulta deben ser distintas")
	}

	mc := mysql.NewConfig()
	mc.User = *adminUser
	mc.Passwd = adminPassword
	mc.ParseTime = true
	mc.Timeout = 5 * time.Second
	mc.ReadTimeout = 30 * time.Second
	mc.WriteTimeout = 30 * time.Second
	mc.Collation = "utf8mb4_unicode_ci"
	if *socket != "" {
		mc.Net = "unix"
		mc.Addr = *socket
	} else {
		mc.Net = "tcp"
		mc.Addr = fmt.Sprintf("%s:%d", *host, *port)
	}

	adminDB, err := sql.Open("mysql", mc.FormatDSN())
	if err != nil {
		return mysqlx.Friendly(err)
	}
	defer adminDB.Close()

	ctx := context.Background()
	if err := waitForDB(ctx, adminDB, *wait); err != nil {
		return err
	}
	conn, err := adminDB.Conn(ctx)
	if err != nil {
		return mysqlx.Friendly(err)
	}
	defer conn.Close()

	exists, err := databaseExists(ctx, conn)
	if err != nil {
		return err
	}
	if exists && !*reset {
		return fmt.Errorf("la base %s ya existe. Use --reset para reconstruirla (se perderán los datos)", dbName)
	}
	if exists {
		fmt.Printf("Reconstruyendo la base %s...\n", dbName)
		if _, err := conn.ExecContext(ctx, "DROP DATABASE IF EXISTS `"+dbName+"`"); err != nil {
			return mysqlx.Friendly(err)
		}
	} else {
		fmt.Printf("Creando la base %s...\n", dbName)
	}

	files := []string{
		"01_schema.sql",
		"02_functions.sql",
		"03_views.sql",
		"04_procedures.sql",
		"05_triggers.sql",
	}
	if *seed {
		files = append(files, "06_seed.sql")
	}
	files = append(files, "07_app_users.sql.template")

	for _, name := range files {
		path := filepath.Join(*sqlDir, name)
		data, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("leer %s: %w", name, err)
		}
		script := string(data)
		if name == "07_app_users.sql.template" {
			script = strings.NewReplacer(
				"__APP_HOST__", *appHost,
				"__READ_HOST__", *appHost,
				"__APP_PASSWORD__", escapeSQLInner(appPassword),
				"__READ_PASSWORD__", escapeSQLInner(readPassword),
			).Replace(script)
		}
		if err := executeScript(ctx, conn, name, script); err != nil {
			return err
		}
		fmt.Printf("  aplicado: %s\n", name)
	}

	lookup := func(table, column, value string) (bool, error) {
		var n int
		q := "SELECT COUNT(*) FROM information_schema." + table + " WHERE " + column + " = ?"
		if err := conn.QueryRowContext(ctx, q, value).Scan(&n); err != nil {
			return false, mysqlx.Friendly(err)
		}
		return n > 0, nil
	}
	if ok, err := lookup("SCHEMATA", "SCHEMA_NAME", dbName); err != nil || !ok {
		return fmt.Errorf("verificación de base de datos falló: %w", err)
	}

	appCfg := &config.Config{
		Host: *host, Port: *port, Socket: *socket, Database: dbName,
		User: "taxi_operador", Password: appPassword, Role: config.RoleOperador,
	}
	readCfg := &config.Config{
		Host: *host, Port: *port, Socket: *socket, Database: dbName,
		User: "taxi_consulta", Password: readPassword, Role: config.RoleConsulta,
	}
	if err := verifyPrivileges(ctx, appCfg); err != nil {
		return err
	}
	if err := verifyReadOnly(ctx, readCfg); err != nil {
		return err
	}

	if err := config.WriteFile(*configOut, "taxi_operador", appPassword,
		config.RoleOperador, *host, *port, *socket, dbName); err != nil {
		return fmt.Errorf("escribir configuración del operador: %w", err)
	}
	if err := config.WriteFile(*readOut, "taxi_consulta", readPassword,
		config.RoleConsulta, *host, *port, *socket, dbName); err != nil {
		return fmt.Errorf("escribir configuración de consulta: %w", err)
	}

	fmt.Println()
	fmt.Println("Preparación completada.")
	fmt.Printf("  Base de datos:         %s\n", dbName)
	fmt.Println("  Usuario operador:      taxi_operador (privilegios mínimos, API de negocio)")
	fmt.Println("  Usuario consulta:      taxi_consulta (solo vistas y funciones de informe)")
	fmt.Printf("  Configuración:         %s (0600)\n", *configOut)
	fmt.Printf("  Configuración lectura: %s (0600)\n", *readOut)
	fmt.Println("  Las contraseñas no se imprimen; están solo en esos archivos locales.")
	fmt.Println("  La aplicación no utiliza la cuenta administradora.")
	return nil
}

func waitForDB(ctx context.Context, db *sql.DB, max time.Duration) error {
	deadline := time.Now().Add(max)
	var last error
	for time.Now().Before(deadline) {
		if err := db.PingContext(ctx); err == nil {
			return nil
		} else {
			last = err
		}
		time.Sleep(time.Second)
	}
	if last == nil {
		last = errors.New("tiempo de espera agotado")
	}
	return fmt.Errorf("MariaDB no está disponible: %w", mysqlx.Friendly(last))
}

func databaseExists(ctx context.Context, conn *sql.Conn) (bool, error) {
	var n int
	err := conn.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM information_schema.SCHEMATA WHERE SCHEMA_NAME = ?`, dbName).Scan(&n)
	if err != nil {
		return false, mysqlx.Friendly(err)
	}
	return n > 0, nil
}

func executeScript(ctx context.Context, conn *sql.Conn, name, script string) error {
	statements, err := sqlutil.SplitScript(script)
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	for i, stmt := range statements {
		if _, err := conn.ExecContext(ctx, stmt); err != nil {
			return fmt.Errorf("%s, sentencia %d: %w", name, i+1, mysqlx.Friendly(err))
		}
	}
	return nil
}

func verifyPrivileges(ctx context.Context, cfg *config.Config) error {
	db, err := sql.Open("mysql", cfg.MySQLConfig().FormatDSN())
	if err != nil {
		return mysqlx.Friendly(err)
	}
	defer db.Close()
	if err := db.PingContext(ctx); err != nil {
		return fmt.Errorf("el usuario de aplicación no pudo conectar: %w", mysqlx.Friendly(err))
	}
	var n int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM vw_tarifas`).Scan(&n); err != nil {
		return fmt.Errorf("el usuario de aplicación no puede leer sus vistas: %w", mysqlx.Friendly(err))
	}
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM clientes`).Scan(&n); err == nil {
		return errors.New("control de seguridad: taxi_operador puede leer tablas directamente (debe leer solo vistas)")
	}
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM mysql.user`).Scan(&n); err == nil {
		return errors.New("control de seguridad: taxi_operador puede acceder a la base mysql")
	}
	fmt.Println("  verificación: vistas accesibles; tablas directas y mysql.user denegados.")
	return nil
}

func verifyReadOnly(ctx context.Context, cfg *config.Config) error {
	db, err := sql.Open("mysql", cfg.MySQLConfig().FormatDSN())
	if err != nil {
		return mysqlx.Friendly(err)
	}
	defer db.Close()
	if err := db.PingContext(ctx); err != nil {
		return fmt.Errorf("el usuario de consulta no pudo conectar: %w", mysqlx.Friendly(err))
	}
	var n int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM vw_clientes`).Scan(&n); err != nil {
		return fmt.Errorf("el usuario de consulta no puede leer sus vistas: %w", mysqlx.Friendly(err))
	}
	fmt.Println("  verificación: cuenta de consulta solo lectura operativa.")
	return nil
}

func passwordFromEnv(key string) (string, error) {
	v := os.Getenv(key)
	if v == "" {
		return "", nil
	}
	if len(v) < 8 || len(v) > 128 {
		return "", fmt.Errorf("%s debe tener entre 8 y 128 caracteres", key)
	}
	for _, r := range v {
		if r < 0x20 || r == 0x7f {
			return "", fmt.Errorf("%s contiene caracteres de control", key)
		}
	}
	return v, nil
}

func randomPassword() string {
	b := make([]byte, 24)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}

func escapeSQLInner(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `'`, `''`)
	return s
}
