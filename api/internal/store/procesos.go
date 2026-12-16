package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// Proceso is a documented organisational process.
type Proceso struct {
	ID            string `db:"id" json:"id"`
	Codigo        string `db:"codigo" json:"codigo"`
	Nombre        string `db:"nombre" json:"nombre"`
	Descripcion   string `db:"descripcion" json:"descripcion"`
	Clasificacion string `db:"clasificacion" json:"clasificacion"`
	Objetivo      string `db:"objetivo" json:"objetivo"`
	Version       int    `db:"version" json:"version"`
	Activo        bool   `db:"activo" json:"activo"`
	CreadoEn      string `db:"creado_en" json:"creado_en"`
	TotalEtapas   int    `db:"total_etapas" json:"total_etapas"`
}

// Etapa is one ordered step of a process.
type Etapa struct {
	ID               string  `db:"id" json:"id"`
	ProcesoID        string  `db:"proceso_id" json:"proceso_id"`
	Orden            int     `db:"orden" json:"orden"`
	Nombre           string  `db:"nombre" json:"nombre"`
	Descripcion      string  `db:"descripcion" json:"descripcion"`
	RolResponsableID *string `db:"rol_responsable_id" json:"rol_responsable_id"`
	SLAHoras         *int    `db:"sla_horas" json:"sla_horas"`
}

// ListProcesos returns every process with its stage count.
func (s *Store) ListProcesos(ctx context.Context) ([]Proceso, error) {
	var out []Proceso
	err := s.db.SelectContext(ctx, &out, `
		SELECT p.id, p.codigo, p.nombre, p.descripcion, p.clasificacion, p.objetivo,
		       p.version, p.activo, p.creado_en,
		       (SELECT COUNT(*) FROM etapas e WHERE e.proceso_id = p.id) AS total_etapas
		FROM procesos p
		ORDER BY p.codigo`)
	if err != nil {
		return nil, fmt.Errorf("listar procesos: %w", err)
	}
	return out, nil
}

// GetProceso loads one process with its ordered stages.
func (s *Store) GetProceso(ctx context.Context, id string) (Proceso, []Etapa, error) {
	var p Proceso
	err := s.db.GetContext(ctx, &p, `
		SELECT p.id, p.codigo, p.nombre, p.descripcion, p.clasificacion, p.objetivo,
		       p.version, p.activo, p.creado_en,
		       (SELECT COUNT(*) FROM etapas e WHERE e.proceso_id = p.id) AS total_etapas
		FROM procesos p WHERE p.id = ?`, id)
	if errors.Is(err, sql.ErrNoRows) {
		return Proceso{}, nil, ErrNotFound
	}
	if err != nil {
		return Proceso{}, nil, fmt.Errorf("obtener proceso: %w", err)
	}

	var etapas []Etapa
	err = s.db.SelectContext(ctx, &etapas, `
		SELECT id, proceso_id, orden, nombre, descripcion, rol_responsable_id, sla_horas
		FROM etapas WHERE proceso_id = ? ORDER BY orden`, id)
	if err != nil {
		return Proceso{}, nil, fmt.Errorf("listar etapas: %w", err)
	}
	return p, etapas, nil
}

// CreateProceso inserts a documented process and records the event.
func (s *Store) CreateProceso(ctx context.Context, p Proceso, actorID string) (Proceso, error) {
	p.ID = NewID()
	p.Version = 1
	p.Activo = true
	p.CreadoEn = nowUTC()

	if _, err := s.db.ExecContext(ctx, `
		INSERT INTO procesos (id, codigo, nombre, descripcion, clasificacion, objetivo, version, activo, creado_en)
		VALUES (?, ?, ?, ?, ?, ?, ?, 1, ?)`,
		p.ID, p.Codigo, p.Nombre, p.Descripcion, p.Clasificacion, p.Objetivo, p.Version, p.CreadoEn,
	); err != nil {
		return Proceso{}, fmt.Errorf("insertar proceso: %w", err)
	}

	_ = s.LogEvento(ctx, Evento{
		Entidad: "proceso", EntidadID: p.ID, Accion: "created", ActorID: actorPtr(actorID),
		Detalle: p.Codigo + " " + p.Nombre,
	})
	return p, nil
}

// CreateEtapa appends a stage to a process.
func (s *Store) CreateEtapa(ctx context.Context, e Etapa, actorID string) (Etapa, error) {
	if _, err := s.ProcesoExists(ctx, e.ProcesoID); err != nil {
		return Etapa{}, err
	}

	e.ID = NewID()
	if _, err := s.db.ExecContext(ctx, `
		INSERT INTO etapas (id, proceso_id, orden, nombre, descripcion, rol_responsable_id, sla_horas)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		e.ID, e.ProcesoID, e.Orden, e.Nombre, e.Descripcion, e.RolResponsableID, e.SLAHoras,
	); err != nil {
		return Etapa{}, fmt.Errorf("insertar etapa: %w", err)
	}

	_ = s.LogEvento(ctx, Evento{
		Entidad: "proceso", EntidadID: e.ProcesoID, Accion: "stage_added", ActorID: actorPtr(actorID),
		Detalle: e.Nombre,
	})
	return e, nil
}

// ProcesoExists checks a process id.
func (s *Store) ProcesoExists(ctx context.Context, id string) (bool, error) {
	var n int
	if err := s.db.GetContext(ctx, &n, `SELECT COUNT(*) FROM procesos WHERE id = ?`, id); err != nil {
		return false, fmt.Errorf("verificar proceso: %w", err)
	}
	if n == 0 {
		return false, ErrNotFound
	}
	return true, nil
}

func nowUTC() string { return time.Now().UTC().Format(time.RFC3339) }
