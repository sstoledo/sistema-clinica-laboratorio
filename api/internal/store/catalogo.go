package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// Prioridades valid for an exam request.
const (
	PrioridadUrgente = "urgent"
	PrioridadRutina  = "routine"
)

// ValidPrioridad reports whether p is a known priority.
func ValidPrioridad(p string) bool {
	return p == PrioridadUrgente || p == PrioridadRutina
}

// TipoExamen is an exam the laboratory can perform.
type TipoExamen struct {
	ID     string `db:"id" json:"id"`
	Codigo string `db:"codigo" json:"codigo"`
	Nombre string `db:"nombre" json:"nombre"`
	Area   string `db:"area" json:"area"`
	Activo bool   `db:"activo" json:"activo"`
}

// SLARegla is one append-only SLA policy row. A newer vigente_desde supersedes
// older rows for the same exam type and priority; nothing is ever updated.
type SLARegla struct {
	ID           string  `db:"id" json:"id"`
	TipoExamenID string  `db:"tipo_examen_id" json:"tipo_examen_id"`
	TipoExamen   string  `db:"tipo_examen" json:"tipo_examen"`
	Prioridad    string  `db:"prioridad" json:"prioridad"`
	Horas        int     `db:"horas" json:"horas"`
	VigenteDesde string  `db:"vigente_desde" json:"vigente_desde"`
	CreadoPor    *string `db:"creado_por" json:"creado_por"`
	CreadoEn     string  `db:"creado_en" json:"creado_en"`
	EsVigente    bool    `db:"-" json:"es_vigente"`
}

// ListTiposExamen returns the exam catalogue.
func (s *Store) ListTiposExamen(ctx context.Context) ([]TipoExamen, error) {
	var out []TipoExamen
	if err := s.db.SelectContext(ctx, &out,
		`SELECT id, codigo, nombre, area, activo FROM tipos_examen ORDER BY codigo`); err != nil {
		return nil, fmt.Errorf("listar tipos de examen: %w", err)
	}
	return out, nil
}

// ResolveSLA returns the policy in force for an exam type and priority at a
// given instant. This is the only way the system decides what "on time" means.
func (s *Store) ResolveSLA(ctx context.Context, tipoExamenID, prioridad string, at time.Time) (SLARegla, error) {
	var r SLARegla
	err := s.db.GetContext(ctx, &r, `
		SELECT id, tipo_examen_id, prioridad, horas, vigente_desde, creado_por, creado_en
		FROM sla_reglas
		WHERE tipo_examen_id = ? AND prioridad = ? AND vigente_desde <= ?
		ORDER BY vigente_desde DESC
		LIMIT 1`,
		tipoExamenID, prioridad, at.UTC().Format(time.RFC3339))
	if errors.Is(err, sql.ErrNoRows) {
		return SLARegla{}, ErrNotFound
	}
	if err != nil {
		return SLARegla{}, fmt.Errorf("resolver SLA: %w", err)
	}
	return r, nil
}

// ListSLAReglas returns the full policy history, newest first, marking which row
// is currently in force.
func (s *Store) ListSLAReglas(ctx context.Context, tipoExamenID string) ([]SLARegla, error) {
	query := `
		SELECT r.id, r.tipo_examen_id, t.nombre AS tipo_examen, r.prioridad, r.horas,
		       r.vigente_desde, r.creado_por, r.creado_en
		FROM sla_reglas r
		JOIN tipos_examen t ON t.id = r.tipo_examen_id`
	args := []any{}
	if tipoExamenID != "" {
		query += ` WHERE r.tipo_examen_id = ?`
		args = append(args, tipoExamenID)
	}
	query += ` ORDER BY r.tipo_examen_id, r.prioridad, r.vigente_desde DESC`

	var out []SLARegla
	if err := s.db.SelectContext(ctx, &out, query, args...); err != nil {
		return nil, fmt.Errorf("listar reglas de SLA: %w", err)
	}

	now := time.Now().UTC().Format(time.RFC3339)
	// The query orders each (exam, priority) group newest first, so the first
	// row of a group is the one in force — exactly one per group, never all.
	lastKey := ""
	for i := range out {
		key := out[i].TipoExamenID + "|" + out[i].Prioridad
		if key != lastKey {
			lastKey = key
			out[i].EsVigente = out[i].VigenteDesde <= now
		}
	}
	return out, nil
}

// CreateSLARegla appends a new policy version. It never updates an existing row:
// changing the policy means a new effective date, so historical requests keep
// the value they froze at creation time.
func (s *Store) CreateSLARegla(ctx context.Context, r SLARegla, actorID string) (SLARegla, error) {
	r.ID = NewID()
	r.CreadoEn = nowUTC()
	if r.VigenteDesde == "" {
		r.VigenteDesde = r.CreadoEn
	}

	r.CreadoPor = actorPtr(actorID)
	if _, err := s.db.ExecContext(ctx, `
		INSERT INTO sla_reglas (id, tipo_examen_id, prioridad, horas, vigente_desde, creado_por, creado_en)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		r.ID, r.TipoExamenID, r.Prioridad, r.Horas, r.VigenteDesde, r.CreadoPor, r.CreadoEn,
	); err != nil {
		return SLARegla{}, fmt.Errorf("insertar regla de SLA: %w", err)
	}

	if err := s.LogEvento(ctx, Evento{
		Entidad: "sla_regla", EntidadID: r.ID, Accion: "created", ActorID: actorPtr(actorID),
		Detalle: fmt.Sprintf("%s %s -> %d h desde %s", r.TipoExamenID, r.Prioridad, r.Horas, r.VigenteDesde),
	}); err != nil {
		return SLARegla{}, err
	}
	return r, nil
}

// TipoExamenExists checks an exam type id.
func (s *Store) TipoExamenExists(ctx context.Context, id string) (bool, error) {
	var n int
	if err := s.db.GetContext(ctx, &n, `SELECT COUNT(*) FROM tipos_examen WHERE id = ?`, id); err != nil {
		return false, fmt.Errorf("verificar tipo de examen: %w", err)
	}
	return n > 0, nil
}
