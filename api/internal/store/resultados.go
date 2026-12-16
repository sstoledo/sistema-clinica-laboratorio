package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// Resultado is the laboratory output of a request. It is unique per request:
// recording a result twice is a state error, not a duplicate row.
type Resultado struct {
	ID                string  `db:"id" json:"id"`
	SolicitudID       string  `db:"solicitud_id" json:"solicitud_id"`
	LaboratoristaID   string  `db:"laboratorista_id" json:"laboratorista_id"`
	Laboratorista     string  `db:"laboratorista" json:"laboratorista"`
	Valores           string  `db:"valores" json:"valores"`
	Observacion       string  `db:"observacion" json:"observacion"`
	RegistradoEn      string  `db:"registrado_en" json:"registrado_en"`
	ValidadoPor       *string `db:"validado_por" json:"validado_por"`
	ValidadoPorNombre *string `db:"validador" json:"validado_por_nombre"`
	ValidadoEn        *string `db:"validado_en" json:"validado_en"`
}

const resultadoSelect = `
	SELECT r.id, r.solicitud_id, r.laboratorista_id, l.nombre AS laboratorista,
	       r.valores, r.observacion, r.registrado_en, r.validado_por,
	       v.nombre AS validador, r.validado_en
	FROM resultados r
	JOIN usuarios l ON l.id = r.laboratorista_id
	LEFT JOIN usuarios v ON v.id = r.validado_por
`

// GetResultado returns the result of a request.
func (s *Store) GetResultado(ctx context.Context, solicitudID string) (Resultado, error) {
	var out Resultado
	err := s.db.GetContext(ctx, &out, resultadoSelect+` WHERE r.solicitud_id = ?`, solicitudID)
	if errors.Is(err, sql.ErrNoRows) {
		return Resultado{}, ErrNotFound
	}
	if err != nil {
		return Resultado{}, fmt.Errorf("obtener resultado: %w", err)
	}
	return out, nil
}

// CreateResultado records the result, moves the request to result_recorded and
// notifies the requesting physician — all in one transaction. A notification
// that exists without its result (or the reverse) would corrupt the
// "notified on time" indicator, so they commit together.
func (s *Store) CreateResultado(ctx context.Context, solicitudID, laboratoristaID, valores, observacion string) (Resultado, Solicitud, error) {
	actual, err := s.GetSolicitud(ctx, solicitudID)
	if err != nil {
		return Resultado{}, Solicitud{}, err
	}
	if actual.Estado != EstadoEnProgreso {
		return Resultado{}, Solicitud{}, ErrInvalidTransition
	}
	if valores == "" {
		valores = "{}"
	}

	tx, err := s.db.BeginTxx(ctx, nil)
	if err != nil {
		return Resultado{}, Solicitud{}, fmt.Errorf("iniciar resultado: %w", err)
	}
	defer tx.Rollback()

	resultado := Resultado{
		ID:              NewID(),
		SolicitudID:     solicitudID,
		LaboratoristaID: laboratoristaID,
		Valores:         valores,
		Observacion:     observacion,
		RegistradoEn:    nowUTC(),
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO resultados (id, solicitud_id, laboratorista_id, valores, observacion, registrado_en)
		VALUES (?, ?, ?, ?, ?, ?)`,
		resultado.ID, resultado.SolicitudID, resultado.LaboratoristaID,
		resultado.Valores, resultado.Observacion, resultado.RegistradoEn,
	); err != nil {
		return Resultado{}, Solicitud{}, fmt.Errorf("insertar resultado: %w", err)
	}

	if err := applySolicitudState(ctx, tx, solicitudID, EstadoResultado, resultado.RegistradoEn); err != nil {
		return Resultado{}, Solicitud{}, err
	}
	if err := insertEvento(ctx, tx, Evento{
		Entidad: "solicitud", EntidadID: solicitudID, Accion: "result_recorded",
		ActorID:        actorPtr(laboratoristaID),
		EstadoAnterior: strPtr(actual.Estado), EstadoNuevo: strPtr(EstadoResultado),
	}); err != nil {
		return Resultado{}, Solicitud{}, err
	}

	// The physician who requested the exam is the recipient. The row is the
	// evidence the "notified on time" indicator is calculated from.
	if err := insertNotificacion(ctx, tx, Notificacion{
		ID:             NewID(),
		SolicitudID:    solicitudID,
		DestinatarioID: actual.MedicoID,
		Canal:          "app",
		Tipo:           "result_ready",
		EnviadaEn:      resultado.RegistradoEn,
	}); err != nil {
		return Resultado{}, Solicitud{}, err
	}

	if err := tx.Commit(); err != nil {
		return Resultado{}, Solicitud{}, fmt.Errorf("confirmar resultado: %w", err)
	}

	saved, err := s.GetResultado(ctx, solicitudID)
	if err != nil {
		return Resultado{}, Solicitud{}, err
	}
	updated, err := s.GetSolicitud(ctx, solicitudID)
	if err != nil {
		return Resultado{}, Solicitud{}, err
	}
	return saved, updated, nil
}

// ValidateResultado stamps the physician validation on an existing result. A
// second validation keeps the original stamp instead of overwriting history.
func (s *Store) ValidateResultado(ctx context.Context, solicitudID, validadorID string) (Resultado, error) {
	if _, err := s.GetResultado(ctx, solicitudID); err != nil {
		return Resultado{}, err
	}

	at := nowUTC()
	if _, err := s.db.ExecContext(ctx, `
		UPDATE resultados
		SET validado_por = COALESCE(validado_por, ?), validado_en = COALESCE(validado_en, ?)
		WHERE solicitud_id = ?`, validadorID, at, solicitudID); err != nil {
		return Resultado{}, fmt.Errorf("validar resultado: %w", err)
	}

	if err := s.LogEvento(ctx, Evento{
		Entidad: "solicitud", EntidadID: solicitudID, Accion: "result_validated",
		ActorID: actorPtr(validadorID),
	}); err != nil {
		return Resultado{}, err
	}
	return s.GetResultado(ctx, solicitudID)
}
