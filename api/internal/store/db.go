// Package store owns the database: connection, schema migration and every SQL
// query. No ORM: queries are written by hand so the indicators stay readable
// and explainable.
package store

import (
	"embed"
	"fmt"
	"strings"

	"github.com/jmoiron/sqlx"
	_ "modernc.org/sqlite"
)

//go:embed schema.sql
var schemaFS embed.FS

// Store wraps the database handle with the domain queries.
type Store struct {
	db *sqlx.DB
}

// Open connects to the SQLite file, applying the pragmas that make it safe:
// WAL allows readers during a write, busy_timeout waits instead of failing
// immediately, and foreign keys are OFF by default in SQLite so they must be
// enabled explicitly.
func Open(path string) (*Store, error) {
	dsn := fmt.Sprintf(
		"file:%s?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)&_time_format=sqlite",
		path,
	)
	db, err := sqlx.Connect("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("abrir base de datos: %w", err)
	}

	// A single connection removes SQLITE_BUSY entirely. The workload is a
	// handful of writes per second; serialising them costs nothing.
	db.SetMaxOpenConns(1)

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("comprobar base de datos: %w", err)
	}
	return &Store{db: db}, nil
}

// Close releases the database handle.
func (s *Store) Close() error { return s.db.Close() }

// DB exposes the handle for query packages that need it directly.
func (s *Store) DB() *sqlx.DB { return s.db }

// Migrate applies the embedded schema. Every statement is idempotent, so it is
// safe to run on every boot.
func (s *Store) Migrate() error {
	script, err := schemaFS.ReadFile("schema.sql")
	if err != nil {
		return fmt.Errorf("leer esquema: %w", err)
	}
	for _, stmt := range splitStatements(string(script)) {
		if _, err := s.db.Exec(stmt); err != nil {
			return fmt.Errorf("aplicar sentencia del esquema %.80q: %w", stmt, err)
		}
	}
	return nil
}

// splitStatements breaks a SQL script into statements, ignoring blank lines and
// comments. The schema file is written one statement per block ending with ';'.
func splitStatements(script string) []string {
	var (
		out []string
		cur strings.Builder
	)
	for _, line := range strings.Split(script, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "--") {
			continue
		}
		cur.WriteString(line)
		cur.WriteString("\n")
		if strings.HasSuffix(trimmed, ";") {
			out = append(out, cur.String())
			cur.Reset()
		}
	}
	if rest := strings.TrimSpace(cur.String()); rest != "" {
		out = append(out, rest)
	}
	return out
}

// Ping verifies the database answers. Used by the readiness endpoint.
func (s *Store) Ping() error {
	if err := s.db.Ping(); err != nil {
		return err
	}
	var one int
	return s.db.Get(&one, "SELECT 1")
}
