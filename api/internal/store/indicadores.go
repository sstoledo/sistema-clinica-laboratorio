package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"time"
)

// Periodo is a half-open time range [Desde, Hasta) plus the scenario it covers.
// Keeping it half-open avoids the classic double-count on month boundaries.
type Periodo struct {
	Desde     time.Time
	Hasta     time.Time
	Escenario string
}

// IndicadorValor is one indicator with its baseline, target and computed value.
// Calculado is nil when the period has no sample: showing 0 would be a lie.
type IndicadorValor struct {
	Indicador  string   `json:"indicador"`
	Nombre     string   `json:"nombre"`
	Unidad     string   `json:"unidad"`
	Sentido    string   `json:"sentido"`
	Base       float64  `json:"base"`
	Meta       float64  `json:"meta"`
	Calculado  *float64 `json:"calculado"`
	Muestra    int      `json:"muestra"`
	CumpleMeta *bool    `json:"cumple_meta"`
	Definicion string   `json:"definicion"`
	Fuente     string   `json:"fuente"`
}

// Volumen is how much the period contains. Every percentage below is computed
// over one of these counts, so the report can show its own denominators.
type Volumen struct {
	Solicitudes  int `db:"total" json:"solicitudes"`
	ConResultado int `db:"con_resultado" json:"con_resultado"`
	Entregadas   int `db:"entregadas" json:"entregadas"`
	Canceladas   int `db:"canceladas" json:"canceladas"`
}

// AprobacionesResumen aggregates the approval decisions of the period.
type AprobacionesResumen struct {
	Total                 int     `db:"total" json:"total"`
	Aprobadas             int     `db:"aprobadas" json:"aprobadas"`
	Observadas            int     `db:"observadas" json:"observadas"`
	Rechazadas            int     `db:"rechazadas" json:"rechazadas"`
	TasaObservacionPct    float64 `json:"tasa_observacion_pct"`
	TasaRechazoPct        float64 `json:"tasa_rechazo_pct"`
	TiempoPromedioHoras   float64 `json:"tiempo_promedio_horas"`
	ConTiempoDeAprobacion int     `db:"con_tiempo" json:"con_tiempo_de_aprobacion"`
}

// Productividad is per-user throughput, the raw material of the productivity
// indicator.
type Productividad struct {
	UsuarioID              string `db:"usuario_id" json:"usuario_id"`
	Nombre                 string `db:"nombre" json:"nombre"`
	Rol                    string `db:"rol" json:"rol"`
	ResultadosRegistrados  int    `db:"resultados" json:"resultados_registrados"`
	ActividadesCompletadas int    `db:"actividades" json:"actividades_completadas"`
}

// Reporte is the whole performance report for a period.
type Reporte struct {
	Periodo       Periodo             `json:"-"`
	Desde         string              `json:"desde"`
	Hasta         string              `json:"hasta"`
	Escenario     string              `json:"escenario"`
	Volumen       Volumen             `json:"volumen"`
	Indicadores   []IndicadorValor    `json:"indicadores"`
	Aprobaciones  AprobacionesResumen `json:"aprobaciones"`
	Productividad []Productividad     `json:"productividad"`
	PorEstado     map[string]int      `json:"por_estado"`
}

// definiciones documents, in the artifact itself, how each indicator is
// operationalised. A defence question about "how do you measure this?" has an
// answer in the code, not in someone's memory.
var definiciones = map[string]string{
	"ciclo_horas":      "Promedio de horas entre la creación de la solicitud y el registro del resultado, para las solicitudes con resultado registrado.",
	"cumplimiento_pct": "Porcentaje de resultados registrados completados dentro de las horas de SLA congeladas al crear la solicitud.",
	"duplicados_pct":   "Porcentaje de solicitudes canceladas antes de la aprobación; representación digital de solicitudes en papel perdidas o duplicadas.",
	"notificacion_pct": "Porcentaje de resultados registrados cuya notificación se envió dentro del límite configurado después del resultado.",
	"urgentes_pct":     "Porcentaje de solicitudes urgentes con resultado registrado que cumplieron su SLA congelada.",
	"retrabajo_pct":    "Porcentaje de solicitudes creadas como repetición de una solicitud anterior.",
}

// ReporteDesempeno computes the whole report for a period. The "before" values
// come only from indicadores_referencia; everything else is counted from rows.
func (s *Store) ReporteDesempeno(ctx context.Context, p Periodo) (Reporte, error) {
	if p.Escenario == "" {
		p.Escenario = "real"
	}
	if p.Hasta.IsZero() || !p.Hasta.After(p.Desde) {
		return Reporte{}, fmt.Errorf("período no válido: la fecha hasta debe ser posterior a la fecha desde")
	}

	desde := p.Desde.UTC().Format(time.RFC3339)
	hasta := p.Hasta.UTC().Format(time.RFC3339)

	rep := Reporte{
		Desde:     desde,
		Hasta:     hasta,
		Escenario: p.Escenario,
	}

	// Volume of the period.
	if err := s.db.GetContext(ctx, &rep.Volumen, `
		SELECT COUNT(*) AS total,
		       COALESCE(SUM(CASE WHEN fecha_resultado IS NOT NULL THEN 1 ELSE 0 END), 0) AS con_resultado,
		       COALESCE(SUM(CASE WHEN estado = 'delivered' THEN 1 ELSE 0 END), 0) AS entregadas,
		       COALESCE(SUM(CASE WHEN estado = 'cancelled' THEN 1 ELSE 0 END), 0) AS canceladas
		FROM solicitudes
		WHERE escenario = ? AND fecha_solicitud >= ? AND fecha_solicitud < ?`,
		p.Escenario, desde, hasta,
	); err != nil {
		return Reporte{}, fmt.Errorf("volumen: %w", err)
	}

	// Requests with a result: the denominator of cycle time and compliance.
	var completed struct {
		N            int     `db:"n"`
		Ciclo        float64 `db:"ciclo"`
		Cumplimiento float64 `db:"cumplimiento"`
	}
	if err := s.db.GetContext(ctx, &completed, `
		SELECT COUNT(*) AS n,
		       COALESCE(AVG((julianday(fecha_resultado) - julianday(fecha_solicitud)) * 24), 0) AS ciclo,
		       COALESCE(AVG(CASE WHEN (julianday(fecha_resultado) - julianday(fecha_solicitud)) * 24
		                              <= sla_horas_aplicable THEN 1.0 ELSE 0.0 END) * 100, 0) AS cumplimiento
		FROM solicitudes
		WHERE escenario = ? AND fecha_solicitud >= ? AND fecha_solicitud < ?
		  AND fecha_resultado IS NOT NULL`,
		p.Escenario, desde, hasta,
	); err != nil {
		return Reporte{}, fmt.Errorf("tiempo de ciclo: %w", err)
	}

	// Urgent requests only.
	var urgent struct {
		N   int     `db:"n"`
		Pct float64 `db:"pct"`
	}
	if err := s.db.GetContext(ctx, &urgent, `
		SELECT COUNT(*) AS n,
		       COALESCE(AVG(CASE WHEN (julianday(fecha_resultado) - julianday(fecha_solicitud)) * 24
		                              <= sla_horas_aplicable THEN 1.0 ELSE 0.0 END) * 100, 0) AS pct
		FROM solicitudes
		WHERE escenario = ? AND fecha_solicitud >= ? AND fecha_solicitud < ?
		  AND fecha_resultado IS NOT NULL AND prioridad = 'urgent'`,
		p.Escenario, desde, hasta,
	); err != nil {
		return Reporte{}, fmt.Errorf("cumplimiento de urgentes: %w", err)
	}

	// Rework: requests created as a repetition of another one.
	var rework struct {
		N   int     `db:"n"`
		Pct float64 `db:"pct"`
	}
	if err := s.db.GetContext(ctx, &rework, `
		SELECT COUNT(*) AS n,
		       COALESCE(AVG(CASE WHEN repeticion_de IS NOT NULL THEN 1.0 ELSE 0.0 END) * 100, 0) AS pct
		FROM solicitudes
		WHERE escenario = ? AND fecha_solicitud >= ? AND fecha_solicitud < ?`,
		p.Escenario, desde, hasta,
	); err != nil {
		return Reporte{}, fmt.Errorf("retrabajo: %w", err)
	}

	// Notification timeliness, from the notification rows themselves.
	maxHoras, err := s.configInt(ctx, "notificacion_max_horas", 2)
	if err != nil {
		return Reporte{}, err
	}
	var notified struct {
		N   int     `db:"n"`
		Pct float64 `db:"pct"`
	}
	if err := s.db.GetContext(ctx, &notified, `
		SELECT COUNT(*) AS n,
		       COALESCE(AVG(CASE WHEN EXISTS (
		           SELECT 1 FROM notificaciones no
		           WHERE no.solicitud_id = s.id
		             AND (julianday(no.enviada_en) - julianday(s.fecha_resultado)) * 24 <= ?
		       ) THEN 1.0 ELSE 0.0 END) * 100, 0) AS pct
		FROM solicitudes s
		WHERE s.escenario = ? AND s.fecha_solicitud >= ? AND s.fecha_solicitud < ?
		  AND s.fecha_resultado IS NOT NULL`,
		maxHoras, p.Escenario, desde, hasta,
	); err != nil {
		return Reporte{}, fmt.Errorf("oportunidad de la notificación: %w", err)
	}

	// Approval decisions of the period.
	if err := s.db.GetContext(ctx, &rep.Aprobaciones, `
		SELECT COUNT(*) AS total,
		       COALESCE(SUM(CASE WHEN a.decision = 'approved' THEN 1 ELSE 0 END), 0) AS aprobadas,
		       COALESCE(SUM(CASE WHEN a.decision = 'observed' THEN 1 ELSE 0 END), 0) AS observadas,
		       COALESCE(SUM(CASE WHEN a.decision = 'rejected' THEN 1 ELSE 0 END), 0) AS rechazadas
		FROM aprobaciones a
		JOIN solicitudes s ON s.id = a.solicitud_id
		WHERE s.escenario = ? AND a.creado_en >= ? AND a.creado_en < ?`,
		p.Escenario, desde, hasta,
	); err != nil {
		return Reporte{}, fmt.Errorf("aprobaciones: %w", err)
	}
	if rep.Aprobaciones.Total > 0 {
		rep.Aprobaciones.TasaObservacionPct = round1(100 * float64(rep.Aprobaciones.Observadas) / float64(rep.Aprobaciones.Total))
		rep.Aprobaciones.TasaRechazoPct = round1(100 * float64(rep.Aprobaciones.Rechazadas) / float64(rep.Aprobaciones.Total))
	}

	var approvalTime struct {
		N     int     `db:"n"`
		Horas float64 `db:"horas"`
	}
	if err := s.db.GetContext(ctx, &approvalTime, `
		SELECT COUNT(*) AS n,
		       COALESCE(AVG((julianday(fecha_aprobacion) - julianday(fecha_solicitud)) * 24), 0) AS horas
		FROM solicitudes
		WHERE escenario = ? AND fecha_solicitud >= ? AND fecha_solicitud < ?
		  AND fecha_aprobacion IS NOT NULL`,
		p.Escenario, desde, hasta,
	); err != nil {
		return Reporte{}, fmt.Errorf("tiempo de aprobación: %w", err)
	}
	rep.Aprobaciones.TiempoPromedioHoras = round1(approvalTime.Horas)
	rep.Aprobaciones.ConTiempoDeAprobacion = approvalTime.N

	// Requests per state, for the panel.
	rep.PorEstado = map[string]int{}
	rows, err := s.db.QueryContext(ctx, `
		SELECT estado, COUNT(*) FROM solicitudes
		WHERE escenario = ? AND fecha_solicitud >= ? AND fecha_solicitud < ?
		GROUP BY estado`, p.Escenario, desde, hasta)
	if err != nil {
		return Reporte{}, fmt.Errorf("estados: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var estado string
		var n int
		if err := rows.Scan(&estado, &n); err != nil {
			return Reporte{}, fmt.Errorf("leer estado: %w", err)
		}
		rep.PorEstado[estado] = n
	}
	if err := rows.Err(); err != nil {
		return Reporte{}, fmt.Errorf("filas de estados: %w", err)
	}

	// Per-user productivity.
	rep.Productividad = []Productividad{}
	if err := s.db.SelectContext(ctx, &rep.Productividad, `
		SELECT u.id AS usuario_id, u.nombre AS nombre, r.nombre AS rol,
		       (SELECT COUNT(*) FROM resultados x
		        JOIN solicitudes sx ON sx.id = x.solicitud_id
		        WHERE x.laboratorista_id = u.id AND sx.escenario = ?
		          AND x.registrado_en >= ? AND x.registrado_en < ?) AS resultados,
		       (SELECT COUNT(*) FROM actividades a
		        WHERE a.responsable_id = u.id AND a.estado = 'done'
		          AND a.fecha_cierre >= ? AND a.fecha_cierre < ?) AS actividades
		FROM usuarios u
		JOIN roles r ON r.id = u.rol_id
		WHERE u.activo = 1
		ORDER BY resultados DESC, actividades DESC, u.nombre`,
		p.Escenario, desde, hasta, desde, hasta,
	); err != nil {
		return Reporte{}, fmt.Errorf("productividad: %w", err)
	}

	// Indicator rows: baseline and target from the reference table, value from
	// the numbers computed above.
	calculado := map[string]struct {
		Valor   float64
		Muestra int
	}{
		"ciclo_horas":      {completed.Ciclo, completed.N},
		"cumplimiento_pct": {completed.Cumplimiento, completed.N},
		"duplicados_pct":   {pctOf(rep.Volumen.Canceladas, rep.Volumen.Solicitudes), rep.Volumen.Solicitudes},
		"notificacion_pct": {notified.Pct, notified.N},
		"urgentes_pct":     {urgent.Pct, urgent.N},
		"retrabajo_pct":    {rework.Pct, rework.N},
	}

	var referencias []struct {
		Indicador string  `db:"indicador"`
		Nombre    string  `db:"nombre"`
		Unidad    string  `db:"unidad"`
		BaseValor float64 `db:"base_valor"`
		MetaValor float64 `db:"meta_valor"`
		Sentido   string  `db:"sentido"`
		Fuente    string  `db:"fuente"`
	}
	if err := s.db.SelectContext(ctx, &referencias, `
		SELECT indicador, nombre, unidad, base_valor, meta_valor, sentido, fuente
		FROM indicadores_referencia ORDER BY indicador`); err != nil {
		return Reporte{}, fmt.Errorf("indicadores de referencia: %w", err)
	}

	rep.Indicadores = make([]IndicadorValor, 0, len(referencias))
	for _, ref := range referencias {
		value := calculado[ref.Indicador]
		iv := IndicadorValor{
			Indicador:  ref.Indicador,
			Nombre:     ref.Nombre,
			Unidad:     ref.Unidad,
			Sentido:    ref.Sentido,
			Base:       ref.BaseValor,
			Meta:       ref.MetaValor,
			Muestra:    value.Muestra,
			Definicion: definiciones[ref.Indicador],
			Fuente:     ref.Fuente,
		}
		if value.Muestra > 0 {
			v := round1(value.Valor)
			iv.Calculado = &v
			met := false
			if ref.Sentido == "lower_is_better" {
				met = v <= ref.MetaValor
			} else {
				met = v >= ref.MetaValor
			}
			iv.CumpleMeta = &met
		}
		rep.Indicadores = append(rep.Indicadores, iv)
	}

	return rep, nil
}

// configInt reads an integer configuration value with a fallback. A missing key
// is not an error: the documented default applies.
func (s *Store) configInt(ctx context.Context, clave string, fallback int) (int, error) {
	var raw string
	err := s.db.GetContext(ctx, &raw, `SELECT valor FROM config WHERE clave = ?`, clave)
	if errors.Is(err, sql.ErrNoRows) {
		return fallback, nil
	}
	if err != nil {
		return 0, fmt.Errorf("leer configuración %s: %w", clave, err)
	}
	var n int
	if _, err := fmt.Sscanf(raw, "%d", &n); err != nil {
		return fallback, nil
	}
	return n, nil
}

func pctOf(part, total int) float64 {
	if total == 0 {
		return 0
	}
	return 100 * float64(part) / float64(total)
}

func round1(f float64) float64 {
	return math.Round(f*10) / 10
}
