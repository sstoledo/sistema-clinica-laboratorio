package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// Actividad is an assigned piece of work with an owner and a due date.
type Actividad struct {
	ID            string  `db:"id" json:"id"`
	ProcesoID     *string `db:"proceso_id" json:"proceso_id"`
	EtapaID       *string `db:"etapa_id" json:"etapa_id"`
	SolicitudID   *string `db:"solicitud_id" json:"solicitud_id"`
	Titulo        string  `db:"titulo" json:"titulo"`
	Descripcion   string  `db:"descripcion" json:"descripcion"`
	ResponsableID string  `db:"responsable_id" json:"responsable_id"`
	Estado        string  `db:"estado" json:"estado"`
	FechaLimite   *string `db:"fecha_limite" json:"fecha_limite"`
	FechaInicio   *string `db:"fecha_inicio" json:"fecha_inicio"`
	FechaCierre   *string `db:"fecha_cierre" json:"fecha_cierre"`
	CreadoEn      string  `db:"creado_en" json:"creado_en"`
}

// Activity states.
const (
	ActividadPendiente  = "pending"
	ActividadEnCurso    = "in_progress"
	ActividadCompletada = "done"
	ActividadCancelada  = "cancelled"
)

// ValidActividadEstado reports whether e is a known activity state.
func ValidActividadEstado(e string) bool {
	switch e {
	case ActividadPendiente, ActividadEnCurso, ActividadCompletada, ActividadCancelada:
		return true
	}
	return false
}

// ActividadFilter narrows the activity list.
type ActividadFilter struct {
	ResponsableID string
	Estado        string
	SolicitudID   string
	Limit         int
}

// ListActividades returns activities matching the filter, newest due date first.
func (s *Store) ListActividades(ctx context.Context, f ActividadFilter) ([]Actividad, error) {
	if f.Limit <= 0 || f.Limit > 200 {
		f.Limit = 200
	}

	query := `
		SELECT id, proceso_id, etapa_id, solicitud_id, titulo, descripcion, responsable_id,
		       estado, fecha_limite, fecha_inicio, fecha_cierre, creado_en
		FROM actividades
		WHERE 1 = 1`
	args := []any{}

	if f.ResponsableID != "" {
		query += ` AND responsable_id = ?`
		args = append(args, f.ResponsableID)
	}
	if f.Estado != "" {
		query += ` AND estado = ?`
		args = append(args, f.Estado)
	}
	if f.SolicitudID != "" {
		query += ` AND solicitud_id = ?`
		args = append(args, f.SolicitudID)
	}
	query += ` ORDER BY COALESCE(fecha_limite, creado_en) ASC, creado_en DESC LIMIT ?`
	args = append(args, f.Limit)

	var out []Actividad
	if err := s.db.SelectContext(ctx, &out, query, args...); err != nil {
		return nil, fmt.Errorf("listar actividades: %w", err)
	}
	return out, nil
}

// GetActividad loads one activity.
func (s *Store) GetActividad(ctx context.Context, id string) (Actividad, error) {
	var a Actividad
	err := s.db.GetContext(ctx, &a, `
		SELECT id, proceso_id, etapa_id, solicitud_id, titulo, descripcion, responsable_id,
		       estado, fecha_limite, fecha_inicio, fecha_cierre, creado_en
		FROM actividades WHERE id = ?`, id)
	if errors.Is(err, sql.ErrNoRows) {
		return Actividad{}, ErrNotFound
	}
	if err != nil {
		return Actividad{}, fmt.Errorf("obtener actividad: %w", err)
	}
	return a, nil
}

// CreateActividad inserts an activity and records the event.
func (s *Store) CreateActividad(ctx context.Context, a Actividad, actorID string) (Actividad, error) {
	a.ID = NewID()
	a.CreadoEn = nowUTC()
	if a.Estado == "" {
		a.Estado = ActividadPendiente
	}

	if _, err := s.db.ExecContext(ctx, `
		INSERT INTO actividades (id, proceso_id, etapa_id, solicitud_id, titulo, descripcion,
		                         responsable_id, estado, fecha_limite, fecha_inicio, fecha_cierre, creado_en)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		a.ID, a.ProcesoID, a.EtapaID, a.SolicitudID, a.Titulo, a.Descripcion,
		a.ResponsableID, a.Estado, a.FechaLimite, a.FechaInicio, a.FechaCierre, a.CreadoEn,
	); err != nil {
		return Actividad{}, fmt.Errorf("insertar actividad: %w", err)
	}

	_ = s.LogEvento(ctx, Evento{
		Entidad: "actividad", EntidadID: a.ID, Accion: "created", ActorID: actorPtr(actorID),
		EstadoNuevo: strPtr(a.Estado), Detalle: a.Titulo,
	})
	return a, nil
}

// UpdateActividadEstado moves an activity to another state, stamping the start
// and close timestamps the first time they apply.
func (s *Store) UpdateActividadEstado(ctx context.Context, id, nuevoEstado, actorID string) (Actividad, error) {
	actual, err := s.GetActividad(ctx, id)
	if err != nil {
		return Actividad{}, err
	}
	if actual.Estado == nuevoEstado {
		return actual, nil
	}

	now := nowUTC()
	var inicio, cierre *string
	switch nuevoEstado {
	case ActividadEnCurso:
		if actual.FechaInicio == nil {
			inicio = &now
		} else {
			inicio = actual.FechaInicio
		}
		cierre = actual.FechaCierre
	case ActividadCompletada, ActividadCancelada:
		inicio = actual.FechaInicio
		if actual.FechaCierre == nil {
			cierre = &now
		} else {
			cierre = actual.FechaCierre
		}
	default:
		inicio = actual.FechaInicio
		cierre = actual.FechaCierre
	}
	if inicio == nil {
		inicio = actual.FechaInicio
	}

	if _, err := s.db.ExecContext(ctx, `
		UPDATE actividades SET estado = ?, fecha_inicio = ?, fecha_cierre = ? WHERE id = ?`,
		nuevoEstado, inicio, cierre, id,
	); err != nil {
		return Actividad{}, fmt.Errorf("actualizar estado de la actividad: %w", err)
	}

	if err := s.LogEvento(ctx, Evento{
		Entidad: "actividad", EntidadID: id, Accion: "state_changed", ActorID: actorPtr(actorID),
		EstadoAnterior: strPtr(actual.Estado), EstadoNuevo: strPtr(nuevoEstado),
	}); err != nil {
		return Actividad{}, err
	}

	return s.GetActividad(ctx, id)
}

func strPtr(s string) *string { return &s }
