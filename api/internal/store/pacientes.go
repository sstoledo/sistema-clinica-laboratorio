package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// Paciente is a person the laboratory serves. Only the identity data the
// process actually uses is stored; this is not a clinical record.
type Paciente struct {
	ID              string  `db:"id" json:"id"`
	Documento       string  `db:"documento" json:"documento"`
	Nombre          string  `db:"nombre" json:"nombre"`
	FechaNacimiento *string `db:"fecha_nacimiento" json:"fecha_nacimiento"`
	Telefono        string  `db:"telefono" json:"telefono"`
	CreadoEn        string  `db:"creado_en" json:"creado_en"`
}

// ListPacientes returns patients, optionally filtered by a document or name
// fragment. The search is what reception uses before registering a duplicate.
func (s *Store) ListPacientes(ctx context.Context, query string) ([]Paciente, error) {
	rows := []Paciente{}
	sqlQuery := `
		SELECT id, documento, nombre, fecha_nacimiento, telefono, creado_en
		FROM pacientes`
	args := []any{}
	if query != "" {
		sqlQuery += ` WHERE documento LIKE ? OR nombre LIKE ?`
		like := "%" + query + "%"
		args = append(args, like, like)
	}
	sqlQuery += ` ORDER BY nombre LIMIT 200`

	if err := s.db.SelectContext(ctx, &rows, sqlQuery, args...); err != nil {
		return nil, fmt.Errorf("listar pacientes: %w", err)
	}
	return rows, nil
}

// GetPaciente loads one patient.
func (s *Store) GetPaciente(ctx context.Context, id string) (Paciente, error) {
	var p Paciente
	err := s.db.GetContext(ctx, &p, `
		SELECT id, documento, nombre, fecha_nacimiento, telefono, creado_en
		FROM pacientes WHERE id = ?`, id)
	if errors.Is(err, sql.ErrNoRows) {
		return Paciente{}, ErrNotFound
	}
	if err != nil {
		return Paciente{}, fmt.Errorf("obtener paciente: %w", err)
	}
	return p, nil
}

// CreatePaciente registers a patient. Documento is unique: a duplicate is
// reported as a conflict by the caller.
func (s *Store) CreatePaciente(ctx context.Context, p Paciente) (Paciente, error) {
	p.ID = NewID()
	p.CreadoEn = nowUTC()

	if _, err := s.db.ExecContext(ctx, `
		INSERT INTO pacientes (id, documento, nombre, fecha_nacimiento, telefono, creado_en)
		VALUES (?, ?, ?, ?, ?, ?)`,
		p.ID, p.Documento, p.Nombre, p.FechaNacimiento, p.Telefono, p.CreadoEn,
	); err != nil {
		return Paciente{}, fmt.Errorf("insertar paciente: %w", err)
	}
	return p, nil
}

// PacienteExists checks a patient id.
func (s *Store) PacienteExists(ctx context.Context, id string) (bool, error) {
	var n int
	if err := s.db.GetContext(ctx, &n, `SELECT COUNT(*) FROM pacientes WHERE id = ?`, id); err != nil {
		return false, fmt.Errorf("verificar paciente: %w", err)
	}
	return n > 0, nil
}
