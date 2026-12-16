package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// ErrNotFound is returned when a requested row does not exist.
var ErrNotFound = errors.New("no encontrado")

// Usuario is an application user with the role assigned to it.
type Usuario struct {
	ID           string `db:"id"`
	Nombre       string `db:"nombre"`
	Email        string `db:"email"`
	PasswordHash string `db:"password_hash"`
	RolID        string `db:"rol_id"`
	RolNombre    string `db:"rol_nombre"`
	Activo       bool   `db:"activo"`
}

const userSelect = `
	SELECT u.id, u.nombre, u.email, u.password_hash, u.rol_id,
	       r.nombre AS rol_nombre, u.activo
	FROM usuarios u
	JOIN roles r ON r.id = u.rol_id
`

// UserByEmail loads an active-aware user by email. It does not filter by
// activo so the login handler can distinguish "wrong password" from
// "disabled account" while still failing the same way to the caller.
func (s *Store) UserByEmail(ctx context.Context, email string) (Usuario, error) {
	var u Usuario
	err := s.db.GetContext(ctx, &u, userSelect+` WHERE u.email = ?`, email)
	if errors.Is(err, sql.ErrNoRows) {
		return Usuario{}, ErrNotFound
	}
	if err != nil {
		return Usuario{}, fmt.Errorf("consultar usuario por correo: %w", err)
	}
	return u, nil
}

// UserByID loads a user by primary key.
func (s *Store) UserByID(ctx context.Context, id string) (Usuario, error) {
	var u Usuario
	err := s.db.GetContext(ctx, &u, userSelect+` WHERE u.id = ?`, id)
	if errors.Is(err, sql.ErrNoRows) {
		return Usuario{}, ErrNotFound
	}
	if err != nil {
		return Usuario{}, fmt.Errorf("consultar usuario por id: %w", err)
	}
	return u, nil
}

// UsuarioResumen is the roster projection: who exists and which role they hold.
// It deliberately carries no password hash, so a list endpoint cannot leak one.
type UsuarioResumen struct {
	ID     string `db:"id" json:"id"`
	Nombre string `db:"nombre" json:"nombre"`
	Email  string `db:"email" json:"email"`
	Rol    string `db:"rol" json:"rol"`
}

// ListUsuarios returns the active roster, ordered by role then name. The
// activity form needs it to assign a responsable by name instead of by raw id.
func (s *Store) ListUsuarios(ctx context.Context) ([]UsuarioResumen, error) {
	var out []UsuarioResumen
	err := s.db.SelectContext(ctx, &out, `
		SELECT u.id, u.nombre, u.email, r.nombre AS rol
		FROM usuarios u
		JOIN roles r ON r.id = u.rol_id
		WHERE u.activo = 1
		ORDER BY r.nombre, u.nombre`)
	if err != nil {
		return nil, fmt.Errorf("consultar usuarios: %w", err)
	}
	return out, nil
}

// PermissionsByRole returns every permission granted to a role.
func (s *Store) PermissionsByRole(ctx context.Context, rolID string) ([]string, error) {
	var permisos []string
	err := s.db.SelectContext(ctx, &permisos,
		`SELECT permiso FROM rol_permisos WHERE rol_id = ? ORDER BY permiso`, rolID)
	if err != nil {
		return nil, fmt.Errorf("consultar permisos: %w", err)
	}
	return permisos, nil
}

// CreateSession persists a session. Only the hash of the token is stored.
func (s *Store) CreateSession(ctx context.Context, tokenHash, usuarioID string, expires time.Time) error {
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO sesiones (token_hash, usuario_id, creada_en, expira_en) VALUES (?, ?, ?, ?)`,
		tokenHash, usuarioID, now, expires.UTC().Format(time.RFC3339),
	)
	if err != nil {
		return fmt.Errorf("insertar sesión: %w", err)
	}
	return nil
}

// SessionUser resolves a live session to its user.
func (s *Store) SessionUser(ctx context.Context, tokenHash string) (Usuario, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	var u Usuario
	err := s.db.GetContext(ctx, &u, userSelect+`
		JOIN sesiones se ON se.usuario_id = u.id
		WHERE se.token_hash = ? AND se.expira_en > ?`, tokenHash, now)
	if errors.Is(err, sql.ErrNoRows) {
		return Usuario{}, ErrNotFound
	}
	if err != nil {
		return Usuario{}, fmt.Errorf("consultar usuario de la sesión: %w", err)
	}
	return u, nil
}

// DeleteSession removes one session. Used by logout.
func (s *Store) DeleteSession(ctx context.Context, tokenHash string) error {
	if _, err := s.db.ExecContext(ctx, `DELETE FROM sesiones WHERE token_hash = ?`, tokenHash); err != nil {
		return fmt.Errorf("eliminar sesión: %w", err)
	}
	return nil
}

// DeleteExpiredSessions prunes rows that can no longer authenticate anyone.
func (s *Store) DeleteExpiredSessions(ctx context.Context) error {
	now := time.Now().UTC().Format(time.RFC3339)
	if _, err := s.db.ExecContext(ctx, `DELETE FROM sesiones WHERE expira_en <= ?`, now); err != nil {
		return fmt.Errorf("limpiar sesiones: %w", err)
	}
	return nil
}
