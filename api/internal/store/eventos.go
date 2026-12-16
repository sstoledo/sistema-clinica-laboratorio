package store

import (
	"context"
	"database/sql"
	"fmt"
)

// Evento is one entry of the audit trail. Every state or configuration change
// writes one, which answers the "no traceability" problem of the AS-IS process.
type Evento struct {
	ID             string  `db:"id" json:"id"`
	Entidad        string  `db:"entidad" json:"entidad"`
	EntidadID      string  `db:"entidad_id" json:"entidad_id"`
	Accion         string  `db:"accion" json:"accion"`
	ActorID        *string `db:"actor_id" json:"actor_id"`
	EstadoAnterior *string `db:"estado_anterior" json:"estado_anterior"`
	EstadoNuevo    *string `db:"estado_nuevo" json:"estado_nuevo"`
	Detalle        string  `db:"detalle" json:"detalle"`
	CreadoEn       string  `db:"creado_en" json:"creado_en"`
}

// execer is satisfied by *sqlx.DB and *sqlx.Tx, so the audit insert can run
// inside the same transaction as the change it documents.
type execer interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

// insertEvento appends the audit row through the given executor.
func insertEvento(ctx context.Context, ex execer, e Evento) error {
	if e.ID == "" {
		e.ID = NewID()
	}
	if e.CreadoEn == "" {
		e.CreadoEn = nowUTC()
	}
	_, err := ex.ExecContext(ctx, `
		INSERT INTO eventos (id, entidad, entidad_id, accion, actor_id,
		                     estado_anterior, estado_nuevo, detalle, creado_en)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		e.ID, e.Entidad, e.EntidadID, e.Accion, e.ActorID,
		e.EstadoAnterior, e.EstadoNuevo, e.Detalle, e.CreadoEn,
	)
	if err != nil {
		return fmt.Errorf("insertar evento: %w", err)
	}
	return nil
}

// LogEvento appends an audit entry. Failures are the caller's decision: a broken
// audit write must never silently pass in a process-critical path.
func (s *Store) LogEvento(ctx context.Context, e Evento) error {
	return insertEvento(ctx, s.db, e)
}

// actorPtr turns an optional actor id into a NULL-able value. An empty actor
// must be NULL: actor_id carries a foreign key, and "" is not a user.
func actorPtr(id string) *string {
	if id == "" {
		return nil
	}
	return &id
}

// Timeline returns the audit trail of one entity, oldest first. Ordering uses
// rowid as the tie-breaker: creado_en has second precision, so several events of
// one transition share a timestamp and must keep insertion order.
func (s *Store) Timeline(ctx context.Context, entidad, entidadID string) ([]Evento, error) {
	var out []Evento
	err := s.db.SelectContext(ctx, &out, `
		SELECT id, entidad, entidad_id, accion, actor_id, estado_anterior,
		       estado_nuevo, detalle, creado_en
		FROM eventos
		WHERE entidad = ? AND entidad_id = ?
		ORDER BY creado_en, rowid`, entidad, entidadID)
	if err != nil {
		return nil, fmt.Errorf("consultar cronología: %w", err)
	}
	return out, nil
}
