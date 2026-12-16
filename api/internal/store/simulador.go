package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
	"sort"
	"time"

	"github.com/jmoiron/sqlx"
)

// pacienteSimulado is the single patient the generated scenario writes against.
// A dedicated row keeps simulated demand out of the real patient registry.
const pacienteSimulado = "paciente-simulado"

// ErrParametrosSimulacion marks a caller mistake in the scenario parameters, so
// the HTTP layer can answer 400 instead of 500.
var ErrParametrosSimulacion = errors.New("parámetros de simulación no válidos")

// ParametrosSimulacion describes one generated scenario.
type ParametrosSimulacion struct {
	// Semilla makes the scenario reproducible: the same seed produces the same
	// figures, which is what lets the case be defended twice.
	Semilla int64
	N       int
	Desde   time.Time
	Dias    int
}

// ResumenSimulacion is what the generator actually produced.
type ResumenSimulacion struct {
	Escenario    string `json:"escenario"`
	Semilla      int64  `json:"semilla"`
	Solicitudes  int    `json:"solicitudes"`
	Desde        string `json:"desde"`
	Hasta        string `json:"hasta"`
	Canceladas   int    `json:"canceladas"`
	Rechazadas   int    `json:"rechazadas"`
	ConResultado int    `json:"con_resultado"`
	Entregadas   int    `json:"entregadas"`
	Validados    int    `json:"resultados_validados"`
	Notificados  int    `json:"notificaciones_creadas"`
}

// modeloProcesoTOBE is the redesigned process expressed as probabilities. The
// values are the targets of the improvement plan (see indicadores_referencia);
// the generator samples around them and never at 100 %, because a simulated
// process with no residue is a claim nobody believes.
type modeloProcesoTOBE struct {
	CumplimientoRutina  float64
	CumplimientoUrgente float64
	NotificacionATiempo float64
	Duplicados          float64
	Retrabajo           float64
	Rechazadas          float64
	Observadas          float64
	Urgentes            float64
	ResultadoValidado   float64
	EntregaInmediata    float64
}

var modeloDefecto = modeloProcesoTOBE{
	CumplimientoRutina:  0.94,
	CumplimientoUrgente: 0.96,
	NotificacionATiempo: 0.96,
	Duplicados:          0.015,
	Retrabajo:           0.015,
	Rechazadas:          0.02,
	Observadas:          0.08,
	Urgentes:            0.20,
	ResultadoValidado:   0.97,
	EntregaInmediata:    0.94,
}

// decisionSimulada is one approval decision of a generated request.
type decisionSimulada struct {
	decision string
	at       time.Time
}

// solicitudPlan is one generated request, fully decided in memory before a single
// row is written. Planning first keeps every read out of the write transaction:
// the database holds one connection, and a read inside a transaction that owns it
// would wait on itself forever.
type solicitudPlan struct {
	id           string
	codigo       string
	tipoID       string
	prioridad    string
	estado       string
	horasSLA     int
	reglaID      string
	solicitudAt  time.Time
	aprobacionEn string
	inicioEn     string
	resultadoEn  string
	entregaEn    string
	repeticionDe string
	validadoEn   string
	validadoPor  string
	notificacion string
	decisiones   []decisionSimulada
}

// SimularEscenario replaces the simulated scenario with a freshly generated one.
// Real rows are never read into the model and never deleted: the generated
// requests carry escenario='simulated' and nothing else in the database does.
func (s *Store) SimularEscenario(ctx context.Context, p ParametrosSimulacion) (ResumenSimulacion, error) {
	if p.N < 1 || p.N > 5000 {
		return ResumenSimulacion{}, fmt.Errorf("%w: n must be between 1 and 5000", ErrParametrosSimulacion)
	}
	if p.Dias < 1 || p.Dias > 366 {
		return ResumenSimulacion{}, fmt.Errorf("%w: dias must be between 1 and 366", ErrParametrosSimulacion)
	}
	if p.Desde.IsZero() {
		return ResumenSimulacion{}, fmt.Errorf("%w: desde is required", ErrParametrosSimulacion)
	}
	desde := p.Desde.UTC()
	p.Desde = time.Date(desde.Year(), desde.Month(), desde.Day(), 0, 0, 0, 0, time.UTC)

	tipos, err := s.tiposConSLA(ctx, p.Desde)
	if err != nil {
		return ResumenSimulacion{}, err
	}
	laboratorista, err := s.usuarioPorRol(ctx, "laboratorio")
	if err != nil {
		return ResumenSimulacion{}, err
	}
	medico, err := s.usuarioPorRol(ctx, "medico")
	if err != nil {
		return ResumenSimulacion{}, err
	}

	planes, resumen, err := s.planificarEscenario(ctx, p, tipos, laboratorista, medico)
	if err != nil {
		return ResumenSimulacion{}, err
	}

	// Write the scenario in chronological order: a repetition must find its
	// original already inserted, or the foreign key would reject it. Codes are
	// assigned here, so the sequence of a day also reads in time order.
	sort.SliceStable(planes, func(a, b int) bool {
		return planes[a].solicitudAt.Before(planes[b].solicitudAt)
	})
	porDia := map[string]int{}
	for i := range planes {
		claveDia := planes[i].solicitudAt.Format("20060102")
		porDia[claveDia]++
		planes[i].codigo = fmt.Sprintf("SIM-%s-%04d", claveDia, porDia[claveDia])
	}

	tx, err := s.db.BeginTxx(ctx, nil)
	if err != nil {
		return ResumenSimulacion{}, fmt.Errorf("iniciar simulación: %w", err)
	}
	defer tx.Rollback()

	if err := borrarEscenarioSimulado(ctx, tx); err != nil {
		return ResumenSimulacion{}, err
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT OR IGNORE INTO pacientes (id, documento, nombre, telefono, creado_en)
		VALUES (?, 'SIM-000', 'Paciente simulado', '', ?)`,
		pacienteSimulado, p.Desde.Format(time.RFC3339),
	); err != nil {
		return ResumenSimulacion{}, fmt.Errorf("paciente simulado: %w", err)
	}
	for _, plan := range planes {
		if err := persistirSolicitudSimulada(ctx, tx, plan, laboratorista, medico); err != nil {
			return ResumenSimulacion{}, err
		}
	}

	if err := tx.Commit(); err != nil {
		return ResumenSimulacion{}, fmt.Errorf("confirmar simulación: %w", err)
	}
	return resumen, nil
}

// planificarEscenario decides every generated request in memory: states, times,
// decisions and counters. Nothing here writes.
//
// Outcomes are assigned by quota, not by an independent coin flip per request.
// Binomial noise would let a 96 % target land at 93 % in a 200-request month, and
// a demonstration that sometimes misses its own target is worthless. Each
// indicator therefore gets exactly the number of favourable cases its target
// requires (rounded in the direction that keeps the target met) and the positions
// are shuffled, so the scenario is exact in aggregate and random in detail.
func (s *Store) planificarEscenario(ctx context.Context, p ParametrosSimulacion,
	tipos []TipoExamen, laboratorista, medico string) ([]solicitudPlan, ResumenSimulacion, error) {
	// One deterministic stream. PCG keeps the sequence stable across runs and
	// machines, which math/rand's default source does not promise.
	rng := rand.New(rand.NewPCG(uint64(p.Semilla), 0x9e3779b97f4a7c15))
	m := modeloDefecto

	resumen := ResumenSimulacion{
		Escenario:   "simulated",
		Semilla:     p.Semilla,
		Solicitudes: p.N,
		Desde:       p.Desde.Format(time.RFC3339),
		Hasta:       p.Desde.AddDate(0, 0, p.Dias).Format(time.RFC3339),
	}

	// Phase 1: the shape of the demand — exam type, priority, arrival time and the
	// SLA frozen at that instant.
	type baseSimulada struct {
		tipo        TipoExamen
		prioridad   string
		solicitudAt time.Time
		regla       SLARegla
	}
	base := make([]baseSimulada, p.N)
	cacheReglas := map[string]SLARegla{}
	urgentes := map[int]bool{}
	for _, i := range rng.Perm(p.N)[:int(math.Round(float64(p.N)*m.Urgentes))] {
		urgentes[i] = true
	}
	for i := 0; i < p.N; i++ {
		tipo := tipos[rng.IntN(len(tipos))]
		prioridad := "routine"
		if urgentes[i] {
			prioridad = "urgent"
		}
		dia := p.Desde.AddDate(0, 0, rng.IntN(p.Dias))
		at := time.Date(dia.Year(), dia.Month(), dia.Day(),
			7+rng.IntN(11), rng.IntN(60), 0, 0, time.UTC)

		clave := tipo.ID + "|" + prioridad + "|" + at.Format(time.RFC3339)
		regla, ok := cacheReglas[clave]
		if !ok {
			resuelta, err := s.ResolveSLA(ctx, tipo.ID, prioridad, at)
			if err != nil {
				return nil, ResumenSimulacion{}, fmt.Errorf("SLA simulado: %w", err)
			}
			cacheReglas[clave] = resuelta
			regla = resuelta
		}
		base[i] = baseSimulada{tipo: tipo, prioridad: prioridad, solicitudAt: at, regla: regla}
	}

	// Phase 2: cancellations and rejections by quota. Floor keeps a
	// lower-is-better percentage at or below its target.
	estados := make([]string, p.N)
	for i := range estados {
		estados[i] = EstadoAprobada
	}
	perm := rng.Perm(p.N)
	nDuplicadas := int(math.Floor(float64(p.N) * m.Duplicados))
	nRechazadas := int(math.Floor(float64(p.N) * m.Rechazadas))
	for _, i := range perm[:nDuplicadas] {
		estados[i] = EstadoCancelada
	}
	for _, i := range perm[nDuplicadas : nDuplicadas+nRechazadas] {
		estados[i] = EstadoRechazada
	}

	// Phase 3: on-time outcomes, computed over the requests that will have a
	// result, split by priority because urgent exams are measured separately.
	var conResultado, deRutina, urgentesConResultado []int
	for i, e := range estados {
		if e != EstadoAprobada {
			continue
		}
		conResultado = append(conResultado, i)
		if base[i].prioridad == "urgent" {
			urgentesConResultado = append(urgentesConResultado, i)
		} else {
			deRutina = append(deRutina, i)
		}
	}

	enTiempo := make([]bool, p.N)
	marcarEnTiempo := func(ids []int, pct float64) {
		k := int(math.Ceil(float64(len(ids)) * pct))
		if k > len(ids) {
			k = len(ids)
		}
		orden := rng.Perm(len(ids))
		for j := 0; j < k; j++ {
			enTiempo[ids[orden[j]]] = true
		}
	}
	marcarEnTiempo(deRutina, m.CumplimientoRutina)
	marcarEnTiempo(urgentesConResultado, m.CumplimientoUrgente)

	notificaATiempo := make([]bool, p.N)
	kNotificadas := int(math.Ceil(float64(len(conResultado)) * m.NotificacionATiempo))
	ordenNotificadas := rng.Perm(len(conResultado))
	for j := 0; j < kNotificadas; j++ {
		notificaATiempo[conResultado[ordenNotificadas[j]]] = true
	}

	// Phase 4: rework. A repetition must point at a request that already existed,
	// so the original is chosen among the requests with an earlier timestamp —
	// not among earlier plan indexes, because plan order is not chronological.
	retrabajo := map[int]int{}
	if p.N > 1 {
		cronologico := make([]int, p.N)
		for i := range cronologico {
			cronologico[i] = i
		}
		sort.SliceStable(cronologico, func(a, b int) bool {
			return base[cronologico[a]].solicitudAt.Before(base[cronologico[b]].solicitudAt)
		})
		posicion := make(map[int]int, p.N)
		for pos, idx := range cronologico {
			posicion[idx] = pos
		}

		// The chronologically first request has nothing before it to repeat.
		candidatos := cronologico[1:]
		orden := rng.Perm(len(candidatos))
		nRetrabajo := int(math.Round(float64(p.N) * m.Retrabajo))
		for j := 0; j < nRetrabajo && j < len(candidatos); j++ {
			idx := candidatos[orden[j]]
			retrabajo[idx] = cronologico[rng.IntN(posicion[idx])]
		}
	}

	// Phase 5: turn every decision into timestamps.
	ids := make([]string, p.N)
	for i := range ids {
		ids[i] = NewID()
	}
	planes := make([]solicitudPlan, 0, p.N)

	for i := 0; i < p.N; i++ {
		b := base[i]
		// Cycle time as a fraction of the frozen SLA: inside it when the request
		// is one of the on-time quota, and a plausible overrun when it is not.
		cycle := cycleHoras(rng, float64(b.regla.Horas), enTiempo[i])
		resultadoAt := b.solicitudAt.Add(time.Duration(cycle * float64(time.Hour)))

		plan := solicitudPlan{
			id:          ids[i],
			tipoID:      b.tipo.ID,
			prioridad:   b.prioridad,
			estado:      estados[i],
			horasSLA:    b.regla.Horas,
			reglaID:     b.regla.ID,
			solicitudAt: b.solicitudAt,
		}
		if original, ok := retrabajo[i]; ok {
			plan.repeticionDe = ids[original]
		}

		switch plan.estado {
		case EstadoCancelada:
			resumen.Canceladas++
		case EstadoRechazada:
			resumen.Rechazadas++
			// A rejection is a decision like any other, made inside the cycle.
			plan.decisiones = append(plan.decisiones, decisionSimulada{
				"rejected",
				b.solicitudAt.Add(time.Duration(cycle * (0.15 + 0.25*rng.Float64()) * float64(time.Hour))),
			})
		case EstadoAprobada:
			// Every decision happens inside the cycle, so an approval can never
			// land after the result it authorised.
			aprobadoAt := b.solicitudAt.Add(time.Duration(cycle * (0.15 + 0.25*rng.Float64()) * float64(time.Hour)))
			if rng.Float64() < m.Observadas {
				observadoAt := b.solicitudAt.Add(time.Duration(cycle * (0.10 + 0.10*rng.Float64()) * float64(time.Hour)))
				plan.decisiones = append(plan.decisiones, decisionSimulada{"observed", observadoAt})
			}
			plan.decisiones = append(plan.decisiones, decisionSimulada{"approved", aprobadoAt})
			plan.aprobacionEn = aprobadoAt.Format(time.RFC3339)
			plan.resultadoEn = resultadoAt.Format(time.RFC3339)
			resumen.ConResultado++

			// The exam starts right after the approval, never before it.
			inicioAt := aprobadoAt.Add(5 * time.Minute)
			if !inicioAt.Before(resultadoAt) {
				inicioAt = aprobadoAt
			}
			plan.inicioEn = inicioAt.Format(time.RFC3339)

			var validadoAt time.Time
			if rng.Float64() < m.ResultadoValidado {
				validadoAt = resultadoAt.Add(time.Duration((0.2 + 1.3*rng.Float64()) * float64(time.Hour)))
				plan.validadoEn = validadoAt.Format(time.RFC3339)
				plan.validadoPor = medico
				resumen.Validados++
			}

			// Delivery follows validation: a result is never handed to the patient
			// before the physician has signed it off.
			if rng.Float64() < m.EntregaInmediata {
				entregaBase := resultadoAt
				if !validadoAt.IsZero() {
					entregaBase = validadoAt
				}
				plan.entregaEn = entregaBase.Add(time.Duration((0.2 + 0.6*rng.Float64()) * float64(time.Hour))).Format(time.RFC3339)
				plan.estado = EstadoEntregada
				resumen.Entregadas++
			} else {
				plan.estado = EstadoResultado
			}

			// The notification delay is what "notified on time" measures.
			demora := notificacionHoras(rng, notificaATiempo[i])
			plan.notificacion = resultadoAt.Add(time.Duration(demora * float64(time.Hour))).Format(time.RFC3339)
			resumen.Notificados++
		}

		planes = append(planes, plan)
	}

	return planes, resumen, nil
}

// persistirSolicitudSimulada writes one planned request with its audit trail,
// decisions, result and notification, all inside the caller's transaction.
func persistirSolicitudSimulada(ctx context.Context, tx *sqlx.Tx, plan solicitudPlan,
	laboratorista, medico string) error {
	var aprobacion, resultado, entrega, repeticion, validadoEn, validadoPor *string
	ptr := func(v string) *string {
		if v == "" {
			return nil
		}
		return &v
	}
	aprobacion = ptr(plan.aprobacionEn)
	resultado = ptr(plan.resultadoEn)
	entrega = ptr(plan.entregaEn)
	repeticion = ptr(plan.repeticionDe)
	validadoEn = ptr(plan.validadoEn)
	validadoPor = ptr(plan.validadoPor)

	if _, err := tx.ExecContext(ctx, `
		INSERT INTO solicitudes (id, codigo, paciente_id, medico_id, tipo_examen_id,
		                         prioridad, estado, observaciones, sla_horas_aplicable,
		                         sla_regla_id, repeticion_de, escenario, fecha_solicitud,
		                         fecha_aprobacion, fecha_resultado, fecha_entrega, creado_en)
		VALUES (?, ?, ?, ?, ?, ?, ?, '', ?, ?, ?, 'simulated', ?, ?, ?, ?, ?)`,
		plan.id, plan.codigo, pacienteSimulado, medico, plan.tipoID,
		plan.prioridad, plan.estado, plan.horasSLA, plan.reglaID, repeticion,
		plan.solicitudAt.Format(time.RFC3339), aprobacion, resultado, entrega,
		plan.solicitudAt.Format(time.RFC3339),
	); err != nil {
		return fmt.Errorf("insertar solicitud simulada: %w", err)
	}

	// Audit trail, so a simulated request shows the same timeline a real one does
	// instead of an empty panel.
	if err := simularEventos(ctx, tx, plan, laboratorista, medico); err != nil {
		return err
	}

	for _, d := range plan.decisiones {
		motivo := ""
		switch d.decision {
		case "observed":
			motivo = "incomplete_data"
		case "rejected":
			motivo = "duplicate"
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO aprobaciones (id, solicitud_id, aprobador_id, decision, motivo_codigo, comentario, creado_en)
			VALUES (?, ?, ?, ?, ?, '', ?)`,
			NewID(), plan.id, laboratorista, d.decision, motivo, d.at.Format(time.RFC3339),
		); err != nil {
			return fmt.Errorf("insertar aprobación simulada: %w", err)
		}
	}

	if plan.resultadoEn == "" {
		return nil
	}

	if _, err := tx.ExecContext(ctx, `
		INSERT INTO resultados (id, solicitud_id, laboratorista_id, valores, observacion,
		                        registrado_en, validado_por, validado_en)
		VALUES (?, ?, ?, '{"simulated":true}', '', ?, ?, ?)`,
		NewID(), plan.id, laboratorista, plan.resultadoEn, validadoPor, validadoEn,
	); err != nil {
		return fmt.Errorf("insertar resultado simulado: %w", err)
	}

	return insertNotificacion(ctx, tx, Notificacion{
		SolicitudID:    plan.id,
		DestinatarioID: medico,
		Canal:          "app",
		Tipo:           "result_ready",
		EnviadaEn:      plan.notificacion,
	})
}

// cycleHoras returns the request-to-result time as a fraction of the SLA.
// On-time results land between 30 % and 95 % of the SLA; misses land between
// 105 % and 170 %, so the overrun stays plausible instead of absurd.
func cycleHoras(rng *rand.Rand, sla float64, onTime bool) float64 {
	if onTime {
		return sla * (0.30 + 0.65*rng.Float64())
	}
	return sla * (1.05 + 0.65*rng.Float64())
}

// notificacionHoras returns the result-to-notification delay.
func notificacionHoras(rng *rand.Rand, onTime bool) float64 {
	if onTime {
		return 0.1 + 1.4*rng.Float64()
	}
	return 3 + 7*rng.Float64()
}

// simularEventos writes the audit trail of one generated request. Only legal
// transitions are written: an observer must not be able to catch the simulation
// claiming a move the state machine forbids, nor a moment that contradicts the
// order of the process.
func simularEventos(ctx context.Context, tx *sqlx.Tx, plan solicitudPlan, laboratorista, medico string) error {
	at := func(v time.Time) string { return v.Format(time.RFC3339) }
	const entidad = "solicitud"

	// sp copies a state into a fresh pointer. The events outlive the code that
	// builds them, so sharing one variable would make every event read back the
	// final state instead of the one it documented.
	sp := func(s string) *string { return &s }

	var (
		pendiente  = EstadoPendiente
		revision   = EstadoEnRevision
		enProgreso = EstadoEnProgreso
		observada  = EstadoObservada
		aprobada   = EstadoAprobada
		resultado  = EstadoResultado
		entregada  = EstadoEntregada
		cancelada  = EstadoCancelada
	)

	eventos := []Evento{{
		Entidad: entidad, EntidadID: plan.id, Accion: "created",
		EstadoNuevo: sp(pendiente), CreadoEn: at(plan.solicitudAt),
	}}

	// A cancellation happens straight from pending in this model.
	if plan.estado == EstadoCancelada {
		eventos = append(eventos, Evento{
			Entidad: entidad, EntidadID: plan.id, Accion: "state_changed",
			ActorID:        actorPtr(laboratorista),
			EstadoAnterior: sp(pendiente), EstadoNuevo: sp(cancelada),
			CreadoEn: at(plan.solicitudAt.Add(30 * time.Minute)),
		})
		return escribirEventos(ctx, tx, eventos)
	}

	eventos = append(eventos, Evento{
		Entidad: entidad, EntidadID: plan.id, Accion: "state_changed",
		ActorID:        actorPtr(laboratorista),
		EstadoAnterior: sp(pendiente), EstadoNuevo: sp(revision),
		CreadoEn: at(plan.solicitudAt.Add(10 * time.Minute)),
	})

	anterior := revision
	for _, d := range plan.decisiones {
		eventos = append(eventos, Evento{
			Entidad: entidad, EntidadID: plan.id, Accion: "decision",
			ActorID:        actorPtr(laboratorista),
			EstadoAnterior: sp(anterior), EstadoNuevo: sp(d.decision),
			CreadoEn: at(d.at),
		})
		if d.decision == "observed" {
			// The request goes back to review before it can be decided again.
			eventos = append(eventos, Evento{
				Entidad: entidad, EntidadID: plan.id, Accion: "state_changed",
				ActorID:        actorPtr(laboratorista),
				EstadoAnterior: sp(observada), EstadoNuevo: sp(revision),
				CreadoEn: at(d.at.Add(time.Minute)),
			})
			anterior = revision
			continue
		}
		anterior = d.decision
	}

	if plan.estado == EstadoRechazada {
		return escribirEventos(ctx, tx, eventos)
	}

	eventos = append(eventos, Evento{
		Entidad: entidad, EntidadID: plan.id, Accion: "state_changed",
		ActorID:        actorPtr(laboratorista),
		EstadoAnterior: sp(aprobada), EstadoNuevo: sp(enProgreso),
		CreadoEn: plan.inicioEn,
	})
	if plan.resultadoEn != "" {
		eventos = append(eventos, Evento{
			Entidad: entidad, EntidadID: plan.id, Accion: "result_recorded",
			ActorID:        actorPtr(laboratorista),
			EstadoAnterior: sp(enProgreso), EstadoNuevo: sp(resultado),
			CreadoEn: plan.resultadoEn,
		})
	}
	if plan.validadoEn != "" {
		eventos = append(eventos, Evento{
			Entidad: entidad, EntidadID: plan.id, Accion: "result_validated",
			ActorID: actorPtr(medico), CreadoEn: plan.validadoEn,
		})
	}
	if plan.entregaEn != "" {
		eventos = append(eventos, Evento{
			Entidad: entidad, EntidadID: plan.id, Accion: "state_changed",
			ActorID:        actorPtr(laboratorista),
			EstadoAnterior: sp(resultado), EstadoNuevo: sp(entregada),
			CreadoEn: plan.entregaEn,
		})
	}
	return escribirEventos(ctx, tx, eventos)
}

func escribirEventos(ctx context.Context, tx *sqlx.Tx, eventos []Evento) error {
	for _, e := range eventos {
		if err := insertEvento(ctx, tx, e); err != nil {
			return fmt.Errorf("auditoría simulada: %w", err)
		}
	}
	return nil
}

// borrarEscenarioSimulado removes the generated scenario. Children cascade from
// solicitudes; eventos has no foreign key, so it is deleted explicitly, and the
// repetition self-reference is cleared before the rows it points at disappear.
func borrarEscenarioSimulado(ctx context.Context, tx *sqlx.Tx) error {
	stmts := []string{
		`UPDATE solicitudes SET repeticion_de = NULL WHERE escenario = 'simulated'`,
		`DELETE FROM eventos WHERE entidad = 'solicitud'
		   AND entidad_id IN (SELECT id FROM solicitudes WHERE escenario = 'simulated')`,
		`DELETE FROM solicitudes WHERE escenario = 'simulated'`,
	}
	for _, q := range stmts {
		if _, err := tx.ExecContext(ctx, q); err != nil {
			return fmt.Errorf("limpiar escenario simulado: %w", err)
		}
	}
	return nil
}

// tiposConSLA returns the exam types that have a policy in force for both
// priorities, because a request without a frozen SLA could not be measured.
func (s *Store) tiposConSLA(ctx context.Context, at time.Time) ([]TipoExamen, error) {
	todos, err := s.ListTiposExamen(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]TipoExamen, 0, len(todos))
	for _, t := range todos {
		if !t.Activo {
			continue
		}
		ok := true
		for _, prioridad := range []string{"routine", "urgent"} {
			if _, err := s.ResolveSLA(ctx, t.ID, prioridad, at); err != nil {
				ok = false
				break
			}
		}
		if ok {
			out = append(out, t)
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("ningún tipo de examen activo tiene una regla de SLA para ambas prioridades")
	}
	return out, nil
}

// usuarioPorRol returns the id of the first active user of a role.
func (s *Store) usuarioPorRol(ctx context.Context, rol string) (string, error) {
	var id string
	err := s.db.GetContext(ctx, &id, `
		SELECT u.id FROM usuarios u
		JOIN roles r ON r.id = u.rol_id
		WHERE r.nombre = ? AND u.activo = 1
		ORDER BY u.creado_en, u.id
		LIMIT 1`, rol)
	if errors.Is(err, sql.ErrNoRows) {
		return "", fmt.Errorf("no hay un usuario activo con el rol %s", rol)
	}
	if err != nil {
		return "", fmt.Errorf("buscar usuario por rol %s: %w", rol, err)
	}
	return id, nil
}
