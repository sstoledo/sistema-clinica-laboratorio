package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// Notificacion is an in-app notification with its send timestamp. The
// "notified on time" indicator is computed from these rows: nothing is assumed
// to have been notified.
type Notificacion struct {
	ID              string  `db:"id" json:"id"`
	SolicitudID     string  `db:"solicitud_id" json:"solicitud_id"`
	SolicitudCodigo string  `db:"solicitud_codigo" json:"solicitud_codigo"`
	DestinatarioID  string  `db:"destinatario_id" json:"destinatario_id"`
	Canal           string  `db:"canal" json:"canal"`
	Tipo            string  `db:"tipo" json:"tipo"`
	EnviadaEn       string  `db:"enviada_en" json:"enviada_en"`
	LeidaEn         *string `db:"leida_en" json:"leida_en"`
}

// insertNotificacion writes a notification through the given executor so it can
// live inside the transaction of the change it reports.
func insertNotificacion(ctx context.Context, ex execer, n Notificacion) error {
	if n.ID == "" {
		n.ID = NewID()
	}
	if n.EnviadaEn == "" {
		n.EnviadaEn = nowUTC()
	}
	if n.Canal == "" {
		n.Canal = "app"
	}
	_, err := ex.ExecContext(ctx, `
		INSERT INTO notificaciones (id, solicitud_id, destinatario_id, canal, tipo, enviada_en)
		VALUES (?, ?, ?, ?, ?, ?)`,
		n.ID, n.SolicitudID, n.DestinatarioID, n.Canal, n.Tipo, n.EnviadaEn,
	)
	if err != nil {
		return fmt.Errorf("insertar notificación: %w", err)
	}
	return nil
}

// ListNotificaciones returns the notifications of one recipient for a scenario,
// newest first. The recipient is always the session user: one person never reads
// another person's inbox. Filtering by scenario keeps the generated TO-BE data
// out of the real operational inbox.
func (s *Store) ListNotificaciones(ctx context.Context, destinatarioID string, unreadOnly bool, escenario string) ([]Notificacion, error) {
	query := `
		SELECT n.id, n.solicitud_id, s.codigo AS solicitud_codigo, n.destinatario_id,
		       n.canal, n.tipo, n.enviada_en, n.leida_en
		FROM notificaciones n
		JOIN solicitudes s ON s.id = n.solicitud_id
		WHERE n.destinatario_id = ? AND s.escenario = ?`
	if unreadOnly {
		query += ` AND n.leida_en IS NULL`
	}
	query += ` ORDER BY n.enviada_en DESC, n.rowid DESC LIMIT 200`

	out := []Notificacion{}
	if err := s.db.SelectContext(ctx, &out, query, destinatarioID, escenario); err != nil {
		return nil, fmt.Errorf("listar notificaciones: %w", err)
	}
	return out, nil
}

// CountNotificacionesNoLeidas returns the unread badge count for one user in one
// scenario, so the badge matches the inbox the user is looking at.
func (s *Store) CountNotificacionesNoLeidas(ctx context.Context, destinatarioID, escenario string) (int, error) {
	var n int
	if err := s.db.GetContext(ctx, &n, `
		SELECT COUNT(*)
		FROM notificaciones n
		JOIN solicitudes s ON s.id = n.solicitud_id
		WHERE n.destinatario_id = ? AND s.escenario = ? AND n.leida_en IS NULL`,
		destinatarioID, escenario); err != nil {
		return 0, fmt.Errorf("contar notificaciones sin leer: %w", err)
	}
	return n, nil
}

// MarkNotificacionLeida stamps the read time. Only the recipient can mark it,
// and a second call is a no-op that keeps the original timestamp.
func (s *Store) MarkNotificacionLeida(ctx context.Context, id, destinatarioID string) (Notificacion, error) {
	var n Notificacion
	err := s.db.GetContext(ctx, &n, `
		SELECT n.id, n.solicitud_id, s.codigo AS solicitud_codigo, n.destinatario_id,
		       n.canal, n.tipo, n.enviada_en, n.leida_en
		FROM notificaciones n
		JOIN solicitudes s ON s.id = n.solicitud_id
		WHERE n.id = ? AND n.destinatario_id = ?`, id, destinatarioID)
	if errors.Is(err, sql.ErrNoRows) {
		return Notificacion{}, ErrNotFound
	}
	if err != nil {
		return Notificacion{}, fmt.Errorf("obtener notificación: %w", err)
	}

	if n.LeidaEn == nil {
		at := nowUTC()
		if _, err := s.db.ExecContext(ctx,
			`UPDATE notificaciones SET leida_en = ? WHERE id = ?`, at, id,
		); err != nil {
			return Notificacion{}, fmt.Errorf("marcar notificación como leída: %w", err)
		}
		n.LeidaEn = &at
	}
	return n, nil
}
