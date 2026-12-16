package store

import (
	"context"
	"fmt"
	"time"

	"github.com/jmoiron/sqlx"
)

// riskLimit caps the panel's action list. The counters next to it are not
// capped, so a full backlog still reports its real size.
const riskLimit = 20

// openStates are the states in which a request is still moving through the
// process. A request in one of them can still miss its frozen SLA.
var openStates = []string{
	EstadoPendiente, EstadoEnRevision, EstadoObservada,
	EstadoAprobada, EstadoEnProgreso, EstadoResultado,
}

// SolicitudEnRiesgo is an open request close to its frozen SLA, or already past
// it. For a panic-negative restante is negative.
type SolicitudEnRiesgo struct {
	ID                 string  `db:"id" json:"id"`
	Codigo             string  `db:"codigo" json:"codigo"`
	Paciente           string  `db:"paciente" json:"paciente"`
	Prioridad          string  `db:"prioridad" json:"prioridad"`
	Estado             string  `db:"estado" json:"estado"`
	SLAHoras           int     `db:"sla_horas_aplicable" json:"sla_horas_aplicable"`
	HorasTranscurridas float64 `db:"horas_transcurridas" json:"horas_transcurridas"`
	HorasRestantes     float64 `json:"horas_restantes"`
	Vencida            bool    `json:"vencida"`
}

// ActividadVencida is an unfinished activity past its due date.
type ActividadVencida struct {
	ID           string  `db:"id" json:"id"`
	Titulo       string  `db:"titulo" json:"titulo"`
	Responsable  string  `db:"responsable" json:"responsable"`
	Estado       string  `db:"estado" json:"estado"`
	FechaLimite  string  `db:"fecha_limite" json:"fecha_limite"`
	HorasRetraso float64 `db:"horas_retraso" json:"horas_retraso"`
}

// PanelTotales counts the whole backlog as of now, not the capped list. It is
// deliberately separate from Reporte.PorEstado, which counts the period.
type PanelTotales struct {
	SLAEnRiesgo            int `db:"sla_en_riesgo" json:"sla_en_riesgo"`
	SLAVencidas            int `db:"sla_vencidas" json:"sla_vencidas"`
	ActividadesVencidas    int `db:"actividades_vencidas" json:"actividades_vencidas"`
	ResultadosSinValidar   int `db:"resultados_sin_validar" json:"resultados_sin_validar"`
	AprobacionesPendientes int `db:"aprobaciones_pendientes" json:"aprobaciones_pendientes"`
	PorEntregar            int `db:"por_entregar" json:"por_entregar"`
	NoLeidas               int `db:"no_leidas" json:"notificaciones_no_leidas"`
}

// Panel is the single screen a manager opens: the report of the period plus the
// live backlog that needs a decision now.
//
// The two scopes never mix: Reporte counts the period, EnRiesgo and Totales are
// a snapshot of now, so a request from last month that is still open appears in
// the backlog even though no period report would count it. Solicitud blocks
// follow the requested scenario; actividades are the process's own work and
// belong to no scenario.
type Panel struct {
	GeneradoEn string `json:"generado_en"`
	// UmbralHoras is how far ahead of its SLA a request enters the risk list.
	// The response states the rule so the reader never has to guess it.
	UmbralHoras         int                 `json:"umbral_horas"`
	Reporte             Reporte             `json:"reporte"`
	EnRiesgo            []SolicitudEnRiesgo `json:"en_riesgo"`
	ActividadesVencidas []ActividadVencida  `json:"actividades_vencidas"`
	Totales             PanelTotales        `json:"totales"`
}

// Panel builds the control panel for a period. It reuses ReporteDesempeno so
// every indicator has exactly one definition in the codebase.
func (s *Store) Panel(ctx context.Context, p Periodo, usuarioID string) (Panel, error) {
	return s.panelAt(ctx, p, usuarioID, time.Now().UTC())
}

// panelAt is Panel with an explicit clock, so the risk list can be asserted
// against known elapsed hours instead of whatever the test run happens to see.
func (s *Store) panelAt(ctx context.Context, p Periodo, usuarioID string, now time.Time) (Panel, error) {
	reporte, err := s.ReporteDesempeno(ctx, p)
	if err != nil {
		return Panel{}, err
	}

	umbral, err := s.configInt(ctx, "panel_alerta_horas", 4)
	if err != nil {
		return Panel{}, err
	}
	at := now.UTC().Format(time.RFC3339)

	panel := Panel{
		GeneradoEn:          at,
		UmbralHoras:         umbral,
		Reporte:             reporte,
		EnRiesgo:            []SolicitudEnRiesgo{},
		ActividadesVencidas: []ActividadVencida{},
	}

	// Open requests inside the alert window, least time left first. A breached
	// request has negative hours left, so it sorts above every request still on
	// time: the panel opens on the worst problem.
	query := `
		SELECT s.id, s.codigo, p.nombre AS paciente, s.prioridad, s.estado,
		       s.sla_horas_aplicable,
		       (julianday(?) - julianday(s.fecha_solicitud)) * 24 AS horas_transcurridas
		FROM solicitudes s
		JOIN pacientes p ON p.id = s.paciente_id
		WHERE s.escenario = ?
		  AND s.estado IN (?)
		  AND (julianday(?) - julianday(s.fecha_solicitud)) * 24 >= s.sla_horas_aplicable - ?
		ORDER BY ROUND(s.sla_horas_aplicable - (julianday(?) - julianday(s.fecha_solicitud)) * 24, 2) ASC,
		         s.fecha_solicitud ASC
		LIMIT ?`
	q, args, err := sqlx.In(query, at, p.Escenario, openStates, at, umbral, at, riskLimit)
	if err != nil {
		return Panel{}, fmt.Errorf("construir consulta de riesgo: %w", err)
	}
	if err := s.db.SelectContext(ctx, &panel.EnRiesgo, s.db.Rebind(q), args...); err != nil {
		return Panel{}, fmt.Errorf("lista de riesgo: %w", err)
	}
	for i := range panel.EnRiesgo {
		row := &panel.EnRiesgo[i]
		row.HorasTranscurridas = round1(row.HorasTranscurridas)
		row.HorasRestantes = round1(float64(row.SLAHoras) - row.HorasTranscurridas)
		row.Vencida = row.HorasRestantes < 0
	}

	// Backlog counters over the whole open set, not over the capped list.
	totQuery, totArgs, err := sqlx.In(`
		SELECT
		  COALESCE(SUM(CASE WHEN (julianday(?) - julianday(s.fecha_solicitud)) * 24
		                         >= s.sla_horas_aplicable - ? THEN 1 ELSE 0 END), 0) AS sla_en_riesgo,
		  COALESCE(SUM(CASE WHEN (julianday(?) - julianday(s.fecha_solicitud)) * 24
		                         >= s.sla_horas_aplicable THEN 1 ELSE 0 END), 0) AS sla_vencidas,
		  COALESCE(SUM(CASE WHEN s.estado = 'in_review' THEN 1 ELSE 0 END), 0) AS aprobaciones_pendientes,
		  COALESCE(SUM(CASE WHEN s.estado = 'result_recorded' THEN 1 ELSE 0 END), 0) AS por_entregar
		FROM solicitudes s
		WHERE s.escenario = ? AND s.estado IN (?)`,
		at, umbral, at, p.Escenario, openStates,
	)
	if err != nil {
		return Panel{}, fmt.Errorf("construir consulta de pendientes: %w", err)
	}
	if err := s.db.GetContext(ctx, &panel.Totales, s.db.Rebind(totQuery), totArgs...); err != nil {
		return Panel{}, fmt.Errorf("totales de pendientes: %w", err)
	}

	// Overdue activities, soonest deadline first.
	actQuery := `
		SELECT a.id, a.titulo, u.nombre AS responsable, a.estado, a.fecha_limite,
		       (julianday(?) - julianday(a.fecha_limite)) * 24 AS horas_retraso
		FROM actividades a
		JOIN usuarios u ON u.id = a.responsable_id
		WHERE a.estado IN ('pending', 'in_progress')
		  AND a.fecha_limite IS NOT NULL
		  AND julianday(a.fecha_limite) < julianday(?)
		ORDER BY julianday(a.fecha_limite) ASC
		LIMIT ?`
	if err := s.db.SelectContext(ctx, &panel.ActividadesVencidas, actQuery, at, at, riskLimit); err != nil {
		return Panel{}, fmt.Errorf("actividades vencidas: %w", err)
	}
	for i := range panel.ActividadesVencidas {
		panel.ActividadesVencidas[i].HorasRetraso = round1(panel.ActividadesVencidas[i].HorasRetraso)
	}
	if err := s.db.GetContext(ctx, &panel.Totales.ActividadesVencidas, `
		SELECT COUNT(*) FROM actividades a
		WHERE a.estado IN ('pending', 'in_progress')
		  AND a.fecha_limite IS NOT NULL
		  AND julianday(a.fecha_limite) < julianday(?)`, at,
	); err != nil {
		return Panel{}, fmt.Errorf("contar actividades vencidas: %w", err)
	}

	// Results awaiting the physician's validation: the bottleneck the process
	// owner most often underestimates.
	if err := s.db.GetContext(ctx, &panel.Totales.ResultadosSinValidar, `
		SELECT COUNT(*)
		FROM resultados r
		JOIN solicitudes s ON s.id = r.solicitud_id
		WHERE r.validado_en IS NULL AND s.escenario = ?`, p.Escenario,
	); err != nil {
		return Panel{}, fmt.Errorf("contar resultados sin validar: %w", err)
	}

	// The unread badge is personal: it comes from the session user's inbox.
	unread, err := s.CountNotificacionesNoLeidas(ctx, usuarioID, p.Escenario)
	if err != nil {
		return Panel{}, err
	}
	panel.Totales.NoLeidas = unread

	return panel, nil
}
