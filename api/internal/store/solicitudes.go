package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jmoiron/sqlx"
)

// Request states. The lifecycle is deliberately linear and auditable:
// pending -> in_review -> approved | observed | rejected
// approved -> in_progress -> result_recorded -> delivered
// Any non-terminal state can be cancelled.
const (
	EstadoPendiente  = "pending"
	EstadoEnRevision = "in_review"
	EstadoAprobada   = "approved"
	EstadoObservada  = "observed"
	EstadoRechazada  = "rejected"
	EstadoEnProgreso = "in_progress"
	EstadoResultado  = "result_recorded"
	EstadoEntregada  = "delivered"
	EstadoCancelada  = "cancelled"
)

// ErrNoSLA is returned when no policy is in force for an exam type and
// priority. Without a policy the request cannot freeze a due time.
var ErrNoSLA = errors.New("no hay una regla de SLA vigente")

// ErrInvalidTransition is returned when a state change is not allowed.
var ErrInvalidTransition = errors.New("transición de estado no válida")

// ErrResultNotValidated is returned if the laboratory tries to deliver a
// request before the requesting physician validates the recorded result.
var ErrResultNotValidated = errors.New("el resultado debe ser validado antes de entregar la solicitud")

// transitions is the single source of truth for the state machine. Anything not
// listed here is rejected, so an accidental PATCH cannot skip a step.
var transitions = map[string][]string{
	EstadoPendiente:  {EstadoEnRevision, EstadoCancelada},
	EstadoEnRevision: {EstadoAprobada, EstadoObservada, EstadoRechazada, EstadoCancelada},
	EstadoObservada:  {EstadoEnRevision, EstadoCancelada},
	EstadoAprobada:   {EstadoEnProgreso, EstadoCancelada},
	EstadoEnProgreso: {EstadoResultado, EstadoCancelada},
	EstadoResultado:  {EstadoEntregada},
	EstadoRechazada:  {},
	EstadoEntregada:  {},
	EstadoCancelada:  {},
}

// ValidSolicitudEstado reports whether e is a known request state.
func ValidSolicitudEstado(e string) bool {
	_, ok := transitions[e]
	return ok
}

// CanTransition reports whether from -> to is a legal move.
func CanTransition(from, to string) bool {
	for _, allowed := range transitions[from] {
		if allowed == to {
			return true
		}
	}
	return false
}

// Solicitud is one laboratory exam request.
type Solicitud struct {
	ID                string  `db:"id" json:"id"`
	Codigo            string  `db:"codigo" json:"codigo"`
	PacienteID        string  `db:"paciente_id" json:"paciente_id"`
	PacienteNombre    string  `db:"paciente_nombre" json:"paciente_nombre"`
	MedicoID          string  `db:"medico_id" json:"medico_id"`
	MedicoNombre      string  `db:"medico_nombre" json:"medico_nombre"`
	TipoExamenID      string  `db:"tipo_examen_id" json:"tipo_examen_id"`
	TipoExamenNombre  string  `db:"tipo_examen_nombre" json:"tipo_examen_nombre"`
	TipoExamenCodigo  string  `db:"tipo_examen_codigo" json:"tipo_examen_codigo"`
	Prioridad         string  `db:"prioridad" json:"prioridad"`
	Estado            string  `db:"estado" json:"estado"`
	Observaciones     string  `db:"observaciones" json:"observaciones"`
	SLAHorasAplicable int     `db:"sla_horas_aplicable" json:"sla_horas_aplicables"`
	SLAReglaID        *string `db:"sla_regla_id" json:"sla_regla_id"`
	RepeticionDe      *string `db:"repeticion_de" json:"repeticion_de"`
	Escenario         string  `db:"escenario" json:"escenario"`
	FechaSolicitud    string  `db:"fecha_solicitud" json:"fecha_solicitud"`
	FechaAprobacion   *string `db:"fecha_aprobacion" json:"fecha_aprobacion"`
	FechaResultado    *string `db:"fecha_resultado" json:"fecha_resultado"`
	FechaEntrega      *string `db:"fecha_entrega" json:"fecha_entrega"`
	CreadoEn          string  `db:"creado_en" json:"creado_en"`
}

const solicitudSelect = `
	SELECT s.id, s.codigo, s.paciente_id, pa.nombre AS paciente_nombre,
	       s.medico_id, u.nombre AS medico_nombre,
	       s.tipo_examen_id, t.nombre AS tipo_examen_nombre, t.codigo AS tipo_examen_codigo,
	       s.prioridad, s.estado, s.observaciones, s.sla_horas_aplicable, s.sla_regla_id,
	       s.repeticion_de, s.escenario, s.fecha_solicitud, s.fecha_aprobacion,
	       s.fecha_resultado, s.fecha_entrega, s.creado_en
	FROM solicitudes s
	JOIN pacientes pa ON pa.id = s.paciente_id
	JOIN usuarios u ON u.id = s.medico_id
	JOIN tipos_examen t ON t.id = s.tipo_examen_id
`

// SolicitudFilter narrows the request list.
type SolicitudFilter struct {
	Estado       string
	Prioridad    string
	MedicoID     string
	PacienteID   string
	TipoExamenID string
	Escenario    string
	Limit        int
}

// ListSolicitudes returns requests matching the filter, newest first.
func (s *Store) ListSolicitudes(ctx context.Context, f SolicitudFilter) ([]Solicitud, error) {
	if f.Limit <= 0 || f.Limit > 500 {
		f.Limit = 200
	}

	query := solicitudSelect + ` WHERE 1 = 1`
	args := []any{}
	if f.Estado != "" {
		query += ` AND s.estado = ?`
		args = append(args, f.Estado)
	}
	if f.Prioridad != "" {
		query += ` AND s.prioridad = ?`
		args = append(args, f.Prioridad)
	}
	if f.MedicoID != "" {
		query += ` AND s.medico_id = ?`
		args = append(args, f.MedicoID)
	}
	if f.PacienteID != "" {
		query += ` AND s.paciente_id = ?`
		args = append(args, f.PacienteID)
	}
	if f.TipoExamenID != "" {
		query += ` AND s.tipo_examen_id = ?`
		args = append(args, f.TipoExamenID)
	}
	if f.Escenario != "" {
		query += ` AND s.escenario = ?`
		args = append(args, f.Escenario)
	}
	query += ` ORDER BY s.fecha_solicitud DESC, s.codigo DESC LIMIT ?`
	args = append(args, f.Limit)

	out := []Solicitud{}
	if err := s.db.SelectContext(ctx, &out, query, args...); err != nil {
		return nil, fmt.Errorf("listar solicitudes: %w", err)
	}
	return out, nil
}

// GetSolicitud loads one request with the display names the UI needs.
func (s *Store) GetSolicitud(ctx context.Context, id string) (Solicitud, error) {
	var out Solicitud
	err := s.db.GetContext(ctx, &out, solicitudSelect+` WHERE s.id = ?`, id)
	if errors.Is(err, sql.ErrNoRows) {
		return Solicitud{}, ErrNotFound
	}
	if err != nil {
		return Solicitud{}, fmt.Errorf("obtener solicitud: %w", err)
	}
	return out, nil
}

// Aprobacion is one decision taken over a request.
type Aprobacion struct {
	ID           string `db:"id" json:"id"`
	SolicitudID  string `db:"solicitud_id" json:"solicitud_id"`
	AprobadorID  string `db:"aprobador_id" json:"aprobador_id"`
	Aprobador    string `db:"aprobador" json:"aprobador"`
	Decision     string `db:"decision" json:"decision"`
	MotivoCodigo string `db:"motivo_codigo" json:"motivo_codigo"`
	Comentario   string `db:"comentario" json:"comentario"`
	CreadoEn     string `db:"creado_en" json:"creado_en"`
}

// ListAprobaciones returns every decision recorded on a request.
func (s *Store) ListAprobaciones(ctx context.Context, solicitudID string) ([]Aprobacion, error) {
	out := []Aprobacion{}
	err := s.db.SelectContext(ctx, &out, `
		SELECT a.id, a.solicitud_id, a.aprobador_id, u.nombre AS aprobador,
		       a.decision, a.motivo_codigo, a.comentario, a.creado_en
		FROM aprobaciones a
		JOIN usuarios u ON u.id = a.aprobador_id
		WHERE a.solicitud_id = ?
		ORDER BY a.creado_en`, solicitudID)
	if err != nil {
		return nil, fmt.Errorf("listar aprobaciones: %w", err)
	}
	return out, nil
}

// CreateSolicitud registers a request, resolving and freezing the SLA in force
// at creation time. Freezing is what keeps past indicators stable when the
// policy changes later.
func (s *Store) CreateSolicitud(ctx context.Context, in Solicitud, actorID string) (Solicitud, error) {
	if !ValidPrioridad(in.Prioridad) {
		return Solicitud{}, fmt.Errorf("la prioridad %q no es válida", in.Prioridad)
	}
	if in.Escenario == "" {
		in.Escenario = "real"
	}
	if in.Escenario != "real" && in.Escenario != "simulated" {
		return Solicitud{}, fmt.Errorf("el escenario %q no es válido", in.Escenario)
	}

	ok, err := s.PacienteExists(ctx, in.PacienteID)
	if err != nil {
		return Solicitud{}, err
	}
	if !ok {
		return Solicitud{}, fmt.Errorf("patient %s: %w", in.PacienteID, ErrNotFound)
	}
	ok, err = s.TipoExamenExists(ctx, in.TipoExamenID)
	if err != nil {
		return Solicitud{}, err
	}
	if !ok {
		return Solicitud{}, fmt.Errorf("tipo de examen %s: %w", in.TipoExamenID, ErrNotFound)
	}

	now := time.Now().UTC()
	regla, err := s.ResolveSLA(ctx, in.TipoExamenID, in.Prioridad, now)
	if errors.Is(err, ErrNotFound) {
		return Solicitud{}, ErrNoSLA
	}
	if err != nil {
		return Solicitud{}, err
	}

	in.ID = NewID()
	in.Estado = EstadoPendiente
	in.SLAHorasAplicable = regla.Horas
	in.SLAReglaID = &regla.ID
	in.FechaSolicitud = now.Format(time.RFC3339)
	in.CreadoEn = in.FechaSolicitud

	// The code is human readable (SOL-20261213-0007). A collision can only
	// happen if rows are deleted; retrying keeps the insert safe anyway.
	for attempt := 0; attempt < 5; attempt++ {
		codigo, err := s.nextSolicitudCodigo(ctx)
		if err != nil {
			return Solicitud{}, err
		}
		in.Codigo = codigo

		_, err = s.db.ExecContext(ctx, `
			INSERT INTO solicitudes (id, codigo, paciente_id, medico_id, tipo_examen_id,
			                         prioridad, estado, observaciones, sla_horas_aplicables,
			                         sla_regla_id, repeticion_de, escenario, fecha_solicitud, creado_en)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			in.ID, in.Codigo, in.PacienteID, in.MedicoID, in.TipoExamenID,
			in.Prioridad, in.Estado, in.Observaciones, in.SLAHorasAplicable,
			in.SLAReglaID, in.RepeticionDe, in.Escenario, in.FechaSolicitud, in.CreadoEn,
		)
		if err == nil {
			break
		}
		if !isUniqueError(err) || attempt == 4 {
			return Solicitud{}, fmt.Errorf("insertar solicitud: %w", err)
		}
	}

	if err := s.LogEvento(ctx, Evento{
		Entidad: "solicitud", EntidadID: in.ID, Accion: "created", ActorID: actorPtr(actorID),
		EstadoNuevo: strPtr(in.Estado),
		Detalle:     fmt.Sprintf("%s %s %dh", in.Codigo, in.Prioridad, in.SLAHorasAplicable),
	}); err != nil {
		return Solicitud{}, err
	}
	return s.GetSolicitud(ctx, in.ID)
}

// ChangeSolicitudEstado performs a legal state transition and records it.
func (s *Store) ChangeSolicitudEstado(ctx context.Context, id, nuevoEstado, actorID string) (Solicitud, error) {
	actual, err := s.GetSolicitud(ctx, id)
	if err != nil {
		return Solicitud{}, err
	}
	if !ValidSolicitudEstado(nuevoEstado) {
		return Solicitud{}, fmt.Errorf("el estado %q no es válido", nuevoEstado)
	}
	if actual.Estado == nuevoEstado {
		return actual, nil
	}
	if !CanTransition(actual.Estado, nuevoEstado) {
		return Solicitud{}, ErrInvalidTransition
	}
	// result_recorded is only reachable through CreateResultado: a request must
	// never claim a result that does not exist in the resultados table.
	if nuevoEstado == EstadoResultado {
		return Solicitud{}, ErrInvalidTransition
	}
	// Delivery requires medical validation. This prevents laboratorio from
	// closing the workflow while the physician has not reviewed the result.
	if nuevoEstado == EstadoEntregada {
		resultado, err := s.GetResultado(ctx, id)
		if err != nil {
			if errors.Is(err, ErrNotFound) {
				return Solicitud{}, ErrInvalidTransition
			}
			return Solicitud{}, err
		}
		if resultado.ValidadoEn == nil {
			return Solicitud{}, ErrResultNotValidated
		}
	}

	tx, err := s.db.BeginTxx(ctx, nil)
	if err != nil {
		return Solicitud{}, fmt.Errorf("iniciar transición: %w", err)
	}
	defer tx.Rollback()

	now := nowUTC()
	if err := applySolicitudState(ctx, tx, id, nuevoEstado, now); err != nil {
		return Solicitud{}, err
	}
	if err := insertEvento(ctx, tx, Evento{
		Entidad: "solicitud", EntidadID: id, Accion: "state_changed", ActorID: actorPtr(actorID),
		EstadoAnterior: strPtr(actual.Estado), EstadoNuevo: strPtr(nuevoEstado),
	}); err != nil {
		return Solicitud{}, err
	}

	if err := tx.Commit(); err != nil {
		return Solicitud{}, fmt.Errorf("confirmar transición: %w", err)
	}
	return s.GetSolicitud(ctx, id)
}

// DecideSolicitud records an approval decision and moves the request in one
// transaction, so a decision can never exist without its state change.
func (s *Store) DecideSolicitud(ctx context.Context, solicitudID, aprobadorID, decision, motivoCodigo, comentario string) (Solicitud, Aprobacion, error) {
	if !ValidDecision(decision) {
		return Solicitud{}, Aprobacion{}, fmt.Errorf("la decisión %q no es válida", decision)
	}
	if decision != EstadoAprobada && strings.TrimSpace(motivoCodigo) == "" {
		return Solicitud{}, Aprobacion{}, errors.New("El código de motivo es obligatorio al observar o rechazar")
	}

	actual, err := s.GetSolicitud(ctx, solicitudID)
	if err != nil {
		return Solicitud{}, Aprobacion{}, err
	}
	if !CanTransition(actual.Estado, decision) {
		return Solicitud{}, Aprobacion{}, ErrInvalidTransition
	}

	tx, err := s.db.BeginTxx(ctx, nil)
	if err != nil {
		return Solicitud{}, Aprobacion{}, fmt.Errorf("iniciar decisión: %w", err)
	}
	defer tx.Rollback()

	aprobacion := Aprobacion{
		ID:           NewID(),
		SolicitudID:  solicitudID,
		AprobadorID:  aprobadorID,
		Decision:     decision,
		MotivoCodigo: motivoCodigo,
		Comentario:   comentario,
		CreadoEn:     nowUTC(),
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO aprobaciones (id, solicitud_id, aprobador_id, decision, motivo_codigo, comentario, creado_en)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		aprobacion.ID, aprobacion.SolicitudID, aprobacion.AprobadorID,
		aprobacion.Decision, aprobacion.MotivoCodigo, aprobacion.Comentario, aprobacion.CreadoEn,
	); err != nil {
		return Solicitud{}, Aprobacion{}, fmt.Errorf("insertar aprobación: %w", err)
	}

	if err := applySolicitudState(ctx, tx, solicitudID, decision, aprobacion.CreadoEn); err != nil {
		return Solicitud{}, Aprobacion{}, err
	}
	if err := insertEvento(ctx, tx, Evento{
		Entidad: "solicitud", EntidadID: solicitudID, Accion: "decision", ActorID: actorPtr(aprobadorID),
		EstadoAnterior: strPtr(actual.Estado), EstadoNuevo: strPtr(decision),
		Detalle: strings.TrimSpace(motivoCodigo + " " + comentario),
	}); err != nil {
		return Solicitud{}, Aprobacion{}, err
	}

	if err := tx.Commit(); err != nil {
		return Solicitud{}, Aprobacion{}, fmt.Errorf("confirmar decisión: %w", err)
	}

	updated, err := s.GetSolicitud(ctx, solicitudID)
	if err != nil {
		return Solicitud{}, Aprobacion{}, err
	}
	return updated, aprobacion, nil
}

// ValidDecision reports whether d is a decision the approval module accepts.
func ValidDecision(d string) bool {
	return d == EstadoAprobada || d == EstadoObservada || d == EstadoRechazada
}

// applySolicitudState writes the new state and stamps the milestone timestamps
// the indicators rely on. Each timestamp is written once, never overwritten.
func applySolicitudState(ctx context.Context, tx *sqlx.Tx, id, nuevoEstado, at string) error {
	switch nuevoEstado {
	case EstadoAprobada:
		if _, err := tx.ExecContext(ctx,
			`UPDATE solicitudes SET estado = ?, fecha_aprobacion = COALESCE(fecha_aprobacion, ?) WHERE id = ?`,
			nuevoEstado, at, id,
		); err != nil {
			return fmt.Errorf("actualizar aprobación de la solicitud: %w", err)
		}
	case EstadoResultado:
		if _, err := tx.ExecContext(ctx,
			`UPDATE solicitudes SET estado = ?, fecha_resultado = COALESCE(fecha_resultado, ?) WHERE id = ?`,
			nuevoEstado, at, id,
		); err != nil {
			return fmt.Errorf("actualizar resultado de la solicitud: %w", err)
		}
	case EstadoEntregada:
		if _, err := tx.ExecContext(ctx,
			`UPDATE solicitudes SET estado = ?, fecha_entrega = COALESCE(fecha_entrega, ?) WHERE id = ?`,
			nuevoEstado, at, id,
		); err != nil {
			return fmt.Errorf("actualizar entrega de la solicitud: %w", err)
		}
	default:
		if _, err := tx.ExecContext(ctx, `UPDATE solicitudes SET estado = ? WHERE id = ?`, nuevoEstado, id); err != nil {
			return fmt.Errorf("actualizar estado de la solicitud: %w", err)
		}
	}
	return nil
}

func (s *Store) nextSolicitudCodigo(ctx context.Context) (string, error) {
	day := time.Now().UTC().Format("20060102")
	prefix := "SOL-" + day + "-"

	var used int
	if err := s.db.GetContext(ctx, &used,
		`SELECT COUNT(*) FROM solicitudes WHERE codigo LIKE ?`, prefix+"%"); err != nil {
		return "", fmt.Errorf("contar solicitudes para el código: %w", err)
	}
	return fmt.Sprintf("%s%04d", prefix, used+1), nil
}

func isUniqueError(err error) bool {
	return err != nil && strings.Contains(err.Error(), "UNIQUE constraint failed")
}
