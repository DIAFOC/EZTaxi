// taxi-privprobe verifica que la cuenta de aplicación tenga exactamente
// los privilegios esperados. Se usa en la matriz de pruebas (P02).
// Nunca imprime contraseñas.
package main

import (
	"context"
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"os"
	"regexp"
	"time"

	"github.com/go-sql-driver/mysql"

	"taxicentral/internal/config"
	"taxicentral/internal/mysqlx"
)

func main() {
	configPath := flag.String("config", "", "configuración del usuario operador")
	readConfigPath := flag.String("read-config", "", "configuración del usuario de consulta (opcional)")
	flag.Parse()
	if *configPath == "" {
		fmt.Fprintln(os.Stderr, "use --config")
		os.Exit(2)
	}
	if err := run(*configPath, *readConfigPath); err != nil {
		fmt.Fprintln(os.Stderr, "FALLO:", err)
		os.Exit(1)
	}
}

func run(operatorPath, readPath string) error {
	cfg, err := config.LoadFile(operatorPath)
	if err != nil {
		return err
	}
	db, err := open(cfg)
	if err != nil {
		return err
	}
	defer db.Close()
	ctx := context.Background()

	var user, database string
	if err := db.QueryRowContext(ctx, `SELECT CURRENT_USER(), DATABASE()`).Scan(&user, &database); err != nil {
		return mysqlx.Friendly(err)
	}
	fmt.Printf("Cuenta de aplicación: %s, base %s\n", user, database)
	grants, err := db.QueryContext(ctx, `SHOW GRANTS FOR CURRENT_USER()`)
	if err == nil {
		fmt.Println("Privilegios efectivos (sin contraseñas):")
		for grants.Next() {
			var g string
			if grants.Scan(&g) == nil {
				fmt.Println("  " + maskPasswordHashes(g))
			}
		}
		grants.Close()
	}

	fail := false
	var n int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM vw_tarifas`).Scan(&n); err != nil {
		fmt.Println("FALLO  vista vw_tarifas no accesible:", mysqlx.Friendly(err))
		fail = true
	} else {
		fmt.Printf("OK     lectura de vista permitida (vw_tarifas: %d filas)\n", n)
	}

	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM clientes`).Scan(&n); err == nil {
		fmt.Println("FALLO  la cuenta puede leer la tabla base clientes directamente")
		fail = true
	} else {
		fmt.Println("OK     lectura directa de tabla base denegada")
	}

	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM mysql.user`).Scan(&n); err == nil {
		fmt.Println("FALLO  la cuenta puede leer mysql.user (otra base lógica)")
		fail = true
	} else {
		fmt.Println("OK     acceso a la base mysql denegado")
	}

	if _, err := db.ExecContext(ctx, `CREATE DATABASE taxi_probe_denegado`); err == nil {
		_, _ = db.ExecContext(ctx, `DROP DATABASE taxi_probe_denegado`)
		fmt.Println("FALLO  la cuenta puede crear bases de datos (privilegio administrativo)")
		fail = true
	} else {
		fmt.Println("OK     acción administrativa CREATE DATABASE denegada")
	}

	// La ejecución de un procedimiento está permitida; una llamada con datos
	// inválidos debe producir un error de negocio (1644), no uno de permisos.
	_, err = db.ExecContext(ctx, `CALL sp_cliente_crear(NULL, NULL, NULL, @probe_id)`)
	if err == nil {
		fmt.Println("FALLO  un procedimiento aceptó datos inválidos inesperadamente")
		fail = true
	} else if number(err) == 1644 {
		fmt.Println("OK     EXECUTE de procedimiento permitido; regla de negocio rechazó datos vacíos")
	} else if number(err) == 1142 || number(err) == 1044 || number(err) == 1370 {
		fmt.Println("FALLO  la cuenta no puede ejecutar los procedimientos previstos:", mysqlx.Friendly(err))
		fail = true
	} else {
		fmt.Println("FALLO  error inesperado al ejecutar procedimiento:", mysqlx.Friendly(err))
		fail = true
	}

	if readPath != "" {
		fmt.Println("--- Cuenta de consulta (RBAC de solo lectura) ---")
		rcfg, err := config.LoadFile(readPath)
		if err != nil {
			return err
		}
		rdb, err := open(rcfg)
		if err != nil {
			return err
		}
		defer rdb.Close()
		var ruser string
		if err := rdb.QueryRowContext(ctx, `SELECT CURRENT_USER()`).Scan(&ruser); err != nil {
			return mysqlx.Friendly(err)
		}
		fmt.Printf("Cuenta de consulta: %s\n", ruser)
		if err := rdb.QueryRowContext(ctx, `SELECT COUNT(*) FROM vw_viajes_detalle`).Scan(&n); err != nil {
			fmt.Println("FALLO  la cuenta de consulta no puede leer vistas:", mysqlx.Friendly(err))
			fail = true
		} else {
			fmt.Println("OK     lectura de vistas permitida para consulta")
		}
		if _, err := rdb.ExecContext(ctx, `CALL sp_cliente_crear('Probe', '5551112222', '', @probe_id)`); err != nil {
			if number(err) == 1142 || number(err) == 1044 || number(err) == 1370 {
				fmt.Println("OK     ejecución de procedimientos de escritura denegada para consulta")
			} else if number(err) == 1644 {
				fmt.Println("FALLO  la cuenta de consulta pudo ejecutar un procedimiento de escritura")
				fail = true
			} else {
				fmt.Println("FALLO  error inesperado en cuenta de consulta:", mysqlx.Friendly(err))
				fail = true
			}
		} else {
			fmt.Println("FALLO  la cuenta de consulta pudo ejecutar sp_cliente_crear")
			fail = true
		}
	}

	if fail {
		return errors.New("se encontraron desviaciones de privilegios")
	}
	fmt.Println("Resultado: privilegios mínimos verificados.")
	return nil
}

func open(cfg *config.Config) (*sql.DB, error) {
	db, err := sql.Open("mysql", cfg.MySQLConfig().FormatDSN())
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(2)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, mysqlx.Friendly(err)
	}
	return db, nil
}

func number(err error) uint16 {
	var me *mysql.MySQLError
	if errors.As(err, &me) {
		return me.Number
	}
	return 0
}

var passwordHashPattern = regexp.MustCompile(`'\*[A-Fa-f0-9]{20,}'`)
var identifiedByPattern = regexp.MustCompile(` IDENTIFIED BY PASSWORD '[^']*'`)
var identifiedViaPattern = regexp.MustCompile(` IDENTIFIED VIA [A-Za-z0-9_]+ USING '[^']*'`)

// maskPasswordHashes evita publicar hashes o cláusulas de contraseña en evidencias.
func maskPasswordHashes(s string) string {
	s = identifiedByPattern.ReplaceAllString(s, "")
	s = identifiedViaPattern.ReplaceAllString(s, "")
	return passwordHashPattern.ReplaceAllString(s, "'<hash-oculto>'")
}
