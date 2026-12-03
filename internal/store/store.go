// Package store concentra el acceso a MariaDB. Todas las lecturas usan
// vistas o funciones almacenadas; todas las escrituras llaman procedimientos.
package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"taxicentral/internal/config"
	"taxicentral/internal/mysqlx"

	_ "github.com/go-sql-driver/mysql"
)

// ErrNotFound indica que no existe la fila solicitada.
var ErrNotFound = errors.New("no existe el registro solicitado")

func mapNotFound(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	return mysqlx.Friendly(err)
}

// Store envuelve la conexión y la configuración efectiva.
type Store struct {
	DB  *sql.DB
	Cfg *config.Config
}

// Open abre la conexión con la cuenta de aplicación y verifica el acceso.
func Open(ctx context.Context, cfg *config.Config) (*Store, error) {
	db, err := sql.Open("mysql", cfg.MySQLConfig().FormatDSN())
	if err != nil {
		return nil, mysqlx.Friendly(err)
	}
	db.SetMaxOpenConns(6)
	db.SetMaxIdleConns(2)
	db.SetConnMaxLifetime(30 * time.Minute)
	db.SetConnMaxIdleTime(5 * time.Minute)
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, mysqlx.Friendly(err)
	}
	return &Store{DB: db, Cfg: cfg}, nil
}

// Close cierra el pool.
func (s *Store) Close() error { return s.DB.Close() }

// SessionInfo describe la conexión actual, sin credenciales.
type SessionInfo struct {
	CurrentUser string
	Database    string
	Version     string
	ServerTime  time.Time
}

// GetSessionInfo lee datos de la sesión actual.
func (s *Store) GetSessionInfo(ctx context.Context) (SessionInfo, error) {
	var info SessionInfo
	err := s.DB.QueryRowContext(ctx,
		`SELECT CURRENT_USER(), COALESCE(DATABASE(), ''), VERSION(), NOW()`).
		Scan(&info.CurrentUser, &info.Database, &info.Version, &info.ServerTime)
	if err != nil {
		return info, mysqlx.Friendly(err)
	}
	return info, nil
}

// Grants devuelve los privilegios efectivos de la cuenta de aplicación.
func (s *Store) Grants(ctx context.Context) ([]string, error) {
	rows, err := s.DB.QueryContext(ctx, `SHOW GRANTS FOR CURRENT_USER()`)
	if err != nil {
		return nil, mysqlx.Friendly(err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var line string
		if err := rows.Scan(&line); err != nil {
			return nil, mysqlx.Friendly(err)
		}
		out = append(out, line)
	}
	return out, mysqlx.Friendly(rows.Err())
}

func (s *Store) call(ctx context.Context, query string, args ...any) error {
	_, err := s.DB.ExecContext(ctx, query, args...)
	return mysqlx.Friendly(err)
}

// callOutID ejecuta un procedimiento con un parámetro OUT en la misma
// conexión y recupera el identificador generado.
func (s *Store) callOutID(ctx context.Context, query string, args ...any) (int64, error) {
	conn, err := s.DB.Conn(ctx)
	if err != nil {
		return 0, mysqlx.Friendly(err)
	}
	defer conn.Close()
	if _, err := conn.ExecContext(ctx, query, args...); err != nil {
		return 0, mysqlx.Friendly(err)
	}
	var id sql.NullInt64
	if err := conn.QueryRowContext(ctx, `SELECT @taxi_nuevo_id`).Scan(&id); err != nil {
		return 0, mysqlx.Friendly(err)
	}
	if !id.Valid {
		return 0, fmt.Errorf("el procedimiento no devolvió el identificador")
	}
	return id.Int64, nil
}
