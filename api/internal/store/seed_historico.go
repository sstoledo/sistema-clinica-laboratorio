package store

import (
	"fmt"
)

// seedHistoricalData loads a fixed set of historical "AS-IS" records as if they
// had been migrated from the clinic's manual logs. The rows are real
// (escenario='real'), dated in a past period, and intentionally reflect the
// pre-improvement performance documented in the process baseline: long cycle
// times, missed SLAs, cancelled/duplicated requests, late notifications and
// rework. They are idempotent, so they load safely on every boot.
func (s *Store) seedHistoricalData() error {
	// Idempotency marker: if the first migrated request exists, the whole set
	// was already loaded.
	var n int
	if err := s.db.Get(&n, `SELECT COUNT(*) FROM solicitudes WHERE id = 'hist-sol-001'`); err != nil {
		return fmt.Errorf("verificar semilla histórica: %w", err)
	}
	if n > 0 {
		// Existing databases may have been seeded with only the old minimal
		// migrated event. Rebuild the historical trail on every boot so the
		// existing data is corrected without affecting real operations.
		return s.rebuildHistoricalTimeline()
	}

	const (
		medico      = "user-medico"
		laboratorio = "user-laboratorio"
		creadoEn    = "2026-04-01T00:00:00Z" // migration/load timestamp
	)

	patients := []struct{ id, doc, nombre, tel, nacido string }{
		{"hist-pac-001", "MIG-001", "Ana Maria Perez", "0991001001", "1985-03-12"},
		{"hist-pac-002", "MIG-002", "Carlos Gomez", "0991001002", "1978-07-25"},
		{"hist-pac-003", "MIG-003", "Lucia Rodriguez", "0991001003", "1992-11-02"},
		{"hist-pac-004", "MIG-004", "Marco Suarez", "0991001004", "1969-01-30"},
		{"hist-pac-005", "MIG-005", "Elena Vargas", "0991001005", "2000-05-18"},
	}
	for _, p := range patients {
		if _, err := s.db.Exec(`
			INSERT OR IGNORE INTO pacientes (id, documento, nombre, telefono, fecha_nacimiento, creado_en)
			VALUES (?, ?, ?, ?, ?, ?)`,
			p.id, p.doc, p.nombre, p.tel, p.nacido, creadoEn,
		); err != nil {
			return fmt.Errorf("sembrar paciente histórico %s: %w", p.id, err)
		}
	}

	type sol struct {
		id, codigo, paciente, examen, prioridad, estado string
		obs                                             string
		sla                                             int
		reglaID                                         string
		repeticionDe                                    *string
		solicitud, aprobacion, resultado, entrega       *string
	}
	ptr := func(v string) *string { return &v }

	sols := []sol{
		// S01 - cancelled before approval (lost/duplicated paper request)
		{id: "hist-sol-001", codigo: "HIST-20260401-001", paciente: "hist-pac-001", examen: "exam-hemograma", prioridad: "routine", estado: "cancelled",
			obs: "Solicitud duplicada en papel (migrada)", sla: 24, reglaID: "exam-hemograma-routine",
			solicitud: ptr("2026-04-01T08:00:00Z")},
		// S02 - urgent, completed very late (120h) + late notification
		{id: "hist-sol-002", codigo: "HIST-20260401-002", paciente: "hist-pac-002", examen: "exam-glucosa", prioridad: "urgent", estado: "delivered",
			obs: "Control de glucosa urgente", sla: 4, reglaID: "exam-glucosa-urgent",
			solicitud: ptr("2026-04-01T09:00:00Z"), aprobacion: ptr("2026-04-01T11:00:00Z"), resultado: ptr("2026-04-06T09:00:00Z"), entrega: ptr("2026-04-06T15:00:00Z")},
		// S03 - cancelled before approval (lost/duplicated)
		{id: "hist-sol-003", codigo: "HIST-20260402-001", paciente: "hist-pac-003", examen: "exam-perfil", prioridad: "routine", estado: "cancelled",
			obs: "Solicitud extraviada y reingresada (migrada)", sla: 24, reglaID: "exam-perfil-routine",
			solicitud: ptr("2026-04-02T08:30:00Z")},
		// S04 - rejected
		{id: "hist-sol-004", codigo: "HIST-20260402-002", paciente: "hist-pac-004", examen: "exam-orina", prioridad: "routine", estado: "rejected",
			obs: "Datos incompletos en orden", sla: 24, reglaID: "exam-orina-routine",
			solicitud: ptr("2026-04-02T10:00:00Z")},
		// S05 - urgent, on time (3h) + on-time notification
		{id: "hist-sol-005", codigo: "HIST-20260403-001", paciente: "hist-pac-005", examen: "exam-hemograma", prioridad: "urgent", estado: "delivered",
			obs: "Preoperatorio urgente", sla: 4, reglaID: "exam-hemograma-urgent",
			solicitud: ptr("2026-04-03T07:00:00Z"), aprobacion: ptr("2026-04-03T07:30:00Z"), resultado: ptr("2026-04-03T10:00:00Z"), entrega: ptr("2026-04-03T11:00:00Z")},
		// S06 - routine, on time (22h) but late notification
		{id: "hist-sol-006", codigo: "HIST-20260403-002", paciente: "hist-pac-001", examen: "exam-glucosa", prioridad: "routine", estado: "delivered",
			obs: "Control rutinario", sla: 24, reglaID: "exam-glucosa-routine",
			solicitud: ptr("2026-04-03T09:00:00Z"), aprobacion: ptr("2026-04-03T10:00:00Z"), resultado: ptr("2026-04-04T07:00:00Z"), entrega: ptr("2026-04-04T16:00:00Z")},
		// S07 - routine, very late (120h), observed then approved, late notification
		{id: "hist-sol-007", codigo: "HIST-20260404-001", paciente: "hist-pac-002", examen: "exam-perfil", prioridad: "routine", estado: "delivered",
			obs: "Perfil lipídico", sla: 24, reglaID: "exam-perfil-routine",
			solicitud: ptr("2026-04-04T08:00:00Z"), aprobacion: ptr("2026-04-04T14:00:00Z"), resultado: ptr("2026-04-09T08:00:00Z"), entrega: ptr("2026-04-09T17:00:00Z")},
		// S08 - routine, on time (22h) + on-time notification
		{id: "hist-sol-008", codigo: "HIST-20260405-001", paciente: "hist-pac-003", examen: "exam-urocultivo", prioridad: "routine", estado: "delivered",
			obs: "Urocultivo por molestias urinarias", sla: 24, reglaID: "exam-urocultivo-routine",
			solicitud: ptr("2026-04-05T08:00:00Z"), aprobacion: ptr("2026-04-05T09:00:00Z"), resultado: ptr("2026-04-06T06:00:00Z"), entrega: ptr("2026-04-06T10:00:00Z")},
		// S09 - urgent, late (29h) + late notification
		{id: "hist-sol-009", codigo: "HIST-20260406-001", paciente: "hist-pac-004", examen: "exam-hemograma", prioridad: "urgent", estado: "delivered",
			obs: "Hemograma urgente", sla: 4, reglaID: "exam-hemograma-urgent",
			solicitud: ptr("2026-04-06T07:30:00Z"), aprobacion: ptr("2026-04-06T09:00:00Z"), resultado: ptr("2026-04-07T12:30:00Z"), entrega: ptr("2026-04-07T18:00:00Z")},
		// S10 - cancelled before approval (lost/duplicated)
		{id: "hist-sol-010", codigo: "HIST-20260406-002", paciente: "hist-pac-005", examen: "exam-orina", prioridad: "routine", estado: "cancelled",
			obs: "Orden duplicada del médico (migrada)", sla: 24, reglaID: "exam-orina-routine",
			solicitud: ptr("2026-04-06T09:00:00Z")},
		// S11 - routine, on time (22h), repetition of S04 (rework) + on-time notification
		{id: "hist-sol-011", codigo: "HIST-20260407-001", paciente: "hist-pac-001", examen: "exam-perfil", prioridad: "routine", estado: "delivered",
			obs: "Reingreso por solicitud rechazada por datos incompletos", sla: 24, reglaID: "exam-perfil-routine",
			repeticionDe: ptr("hist-sol-004"),
			solicitud:    ptr("2026-04-07T08:00:00Z"), aprobacion: ptr("2026-04-07T09:30:00Z"), resultado: ptr("2026-04-08T06:00:00Z"), entrega: ptr("2026-04-08T09:00:00Z")},
		// S12 - urgent, on time (3h) + on-time notification
		{id: "hist-sol-012", codigo: "HIST-20260408-001", paciente: "hist-pac-002", examen: "exam-glucosa", prioridad: "urgent", estado: "delivered",
			obs: "Glucosa urgente control", sla: 4, reglaID: "exam-glucosa-urgent",
			solicitud: ptr("2026-04-08T07:00:00Z"), aprobacion: ptr("2026-04-08T07:40:00Z"), resultado: ptr("2026-04-08T10:00:00Z"), entrega: ptr("2026-04-08T11:30:00Z")},
		// S13 - routine, very late (120h) + late notification
		{id: "hist-sol-013", codigo: "HIST-20260409-001", paciente: "hist-pac-003", examen: "exam-hemograma", prioridad: "routine", estado: "delivered",
			obs: "Hemograma de control", sla: 24, reglaID: "exam-hemograma-routine",
			solicitud: ptr("2026-04-09T08:00:00Z"), aprobacion: ptr("2026-04-09T11:00:00Z"), resultado: ptr("2026-04-14T08:00:00Z"), entrega: ptr("2026-04-14T14:00:00Z")},
		// S14 - rejected
		{id: "hist-sol-014", codigo: "HIST-20260410-001", paciente: "hist-pac-004", examen: "exam-perfil", prioridad: "routine", estado: "rejected",
			obs: "Examen no corresponde a indicación", sla: 24, reglaID: "exam-perfil-routine",
			solicitud: ptr("2026-04-10T09:00:00Z")},
		// S15 - routine, on time (22h) + on-time notification
		{id: "hist-sol-015", codigo: "HIST-20260410-002", paciente: "hist-pac-005", examen: "exam-glucosa", prioridad: "routine", estado: "delivered",
			obs: "Glucosa en ayunas", sla: 24, reglaID: "exam-glucosa-routine",
			solicitud: ptr("2026-04-10T10:00:00Z"), aprobacion: ptr("2026-04-10T11:00:00Z"), resultado: ptr("2026-04-11T08:00:00Z"), entrega: ptr("2026-04-11T09:30:00Z")},
		// S16 - routine, very late (144h), repetition of S10 (rework) + late notification
		{id: "hist-sol-016", codigo: "HIST-20260411-001", paciente: "hist-pac-001", examen: "exam-orina", prioridad: "routine", estado: "delivered",
			obs: "Reingreso por orden duplicada extraviada", sla: 24, reglaID: "exam-orina-routine",
			repeticionDe: ptr("hist-sol-010"),
			solicitud:    ptr("2026-04-11T08:00:00Z"), aprobacion: ptr("2026-04-11T10:00:00Z"), resultado: ptr("2026-04-17T08:00:00Z"), entrega: ptr("2026-04-17T16:00:00Z")},
		// S17 - urgent, late (24h) + on-time notification (notified fast but result was late)
		{id: "hist-sol-017", codigo: "HIST-20260412-001", paciente: "hist-pac-002", examen: "exam-hemograma", prioridad: "urgent", estado: "delivered",
			obs: "Hemograma urgente", sla: 4, reglaID: "exam-hemograma-urgent",
			solicitud: ptr("2026-04-12T07:00:00Z"), aprobacion: ptr("2026-04-12T08:00:00Z"), resultado: ptr("2026-04-13T07:00:00Z"), entrega: ptr("2026-04-13T08:00:00Z")},
		// S18 - routine, on time (22h) + on-time notification
		{id: "hist-sol-018", codigo: "HIST-20260413-001", paciente: "hist-pac-003", examen: "exam-glucosa", prioridad: "routine", estado: "delivered",
			obs: "Control glucosa", sla: 24, reglaID: "exam-glucosa-routine",
			solicitud: ptr("2026-04-13T08:00:00Z"), aprobacion: ptr("2026-04-13T09:00:00Z"), resultado: ptr("2026-04-14T06:00:00Z"), entrega: ptr("2026-04-14T09:00:00Z")},
		// S19 - routine, on time (24h, borderline), observed then approved, late notification
		{id: "hist-sol-019", codigo: "HIST-20260414-001", paciente: "hist-pac-004", examen: "exam-urocultivo", prioridad: "routine", estado: "delivered",
			obs: "Urocultivo de control", sla: 24, reglaID: "exam-urocultivo-routine",
			solicitud: ptr("2026-04-14T08:00:00Z"), aprobacion: ptr("2026-04-14T13:00:00Z"), resultado: ptr("2026-04-15T08:00:00Z"), entrega: ptr("2026-04-15T16:00:00Z")},
		// S20 - routine, on time (23h) + on-time notification
		{id: "hist-sol-020", codigo: "HIST-20260415-001", paciente: "hist-pac-005", examen: "exam-perfil", prioridad: "routine", estado: "delivered",
			obs: "Perfil lipídico control", sla: 24, reglaID: "exam-perfil-routine",
			solicitud: ptr("2026-04-15T09:00:00Z"), aprobacion: ptr("2026-04-15T10:00:00Z"), resultado: ptr("2026-04-16T08:00:00Z"), entrega: ptr("2026-04-16T10:00:00Z")},
	}

	for _, r := range sols {
		if _, err := s.db.Exec(`
			INSERT OR IGNORE INTO solicitudes
				(id, codigo, paciente_id, medico_id, tipo_examen_id, prioridad, estado,
				 observaciones, sla_horas_aplicable, sla_regla_id, repeticion_de,
				 escenario, fecha_solicitud, fecha_aprobacion, fecha_resultado, fecha_entrega, creado_en)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 'real', ?, ?, ?, ?, ?)`,
			r.id, r.codigo, r.paciente, medico, r.examen, r.prioridad, r.estado,
			r.obs, r.sla, r.reglaID, r.repeticionDe,
			r.solicitud, r.aprobacion, r.resultado, r.entrega, r.solicitud,
		); err != nil {
			return fmt.Errorf("sembrar solicitud histórica %s: %w", r.id, err)
		}
	}

	// Approvals (decisions) for requests that reached review.
	type ap struct{ id, sol, decision, motivo, comentario, at string }
	aps := []ap{
		{"hist-ap-001", "hist-sol-002", "approved", "", "Aprobada", "2026-04-01T11:00:00Z"},
		{"hist-ap-002", "hist-sol-004", "rejected", "datos_incompletos", "Orden sin datos clínicos completos", "2026-04-02T11:00:00Z"},
		{"hist-ap-003", "hist-sol-005", "approved", "", "Aprobada urgente", "2026-04-03T07:30:00Z"},
		{"hist-ap-004", "hist-sol-006", "approved", "", "Aprobada", "2026-04-03T10:00:00Z"},
		{"hist-ap-005", "hist-sol-007", "observed", "datos_incompletos", "Falta indicación diagnóstica", "2026-04-04T10:00:00Z"},
		{"hist-ap-006", "hist-sol-007", "approved", "", "Corregido y aprobado", "2026-04-04T14:00:00Z"},
		{"hist-ap-007", "hist-sol-008", "approved", "", "Aprobada", "2026-04-05T09:00:00Z"},
		{"hist-ap-008", "hist-sol-009", "approved", "", "Aprobada", "2026-04-06T09:00:00Z"},
		{"hist-ap-009", "hist-sol-011", "approved", "", "Aprobada reingreso", "2026-04-07T09:30:00Z"},
		{"hist-ap-010", "hist-sol-012", "approved", "", "Aprobada urgente", "2026-04-08T07:40:00Z"},
		{"hist-ap-011", "hist-sol-013", "approved", "", "Aprobada", "2026-04-09T11:00:00Z"},
		{"hist-ap-012", "hist-sol-014", "rejected", "examen_no_corresponde", "No corresponde al cuadro clínico", "2026-04-10T10:00:00Z"},
		{"hist-ap-013", "hist-sol-015", "approved", "", "Aprobada", "2026-04-10T11:00:00Z"},
		{"hist-ap-014", "hist-sol-016", "approved", "", "Aprobada reingreso", "2026-04-11T10:00:00Z"},
		{"hist-ap-015", "hist-sol-017", "approved", "", "Aprobada", "2026-04-12T08:00:00Z"},
		{"hist-ap-016", "hist-sol-018", "approved", "", "Aprobada", "2026-04-13T09:00:00Z"},
		{"hist-ap-017", "hist-sol-019", "observed", "prioridad_incorrecta", "Prioridad mal definida, se corrige", "2026-04-14T10:00:00Z"},
		{"hist-ap-018", "hist-sol-019", "approved", "", "Aprobada tras corrección", "2026-04-14T13:00:00Z"},
		{"hist-ap-019", "hist-sol-020", "approved", "", "Aprobada", "2026-04-15T10:00:00Z"},
	}
	for _, a := range aps {
		if _, err := s.db.Exec(`
			INSERT OR IGNORE INTO aprobaciones (id, solicitud_id, aprobador_id, decision, motivo_codigo, comentario, creado_en)
			VALUES (?, ?, ?, ?, ?, ?, ?)`,
			a.id, a.sol, laboratorio, a.decision, a.motivo, a.comentario, a.at,
		); err != nil {
			return fmt.Errorf("sembrar aprobación histórica %s: %w", a.id, err)
		}
	}

	// Results for requests that reached result_recorded/delivered.
	type res struct{ id, sol, registrado, validadoPor, validadoEn string }
	ress := []res{
		{"hist-res-001", "hist-sol-002", "2026-04-06T09:00:00Z", medico, "2026-04-06T14:00:00Z"},
		{"hist-res-002", "hist-sol-005", "2026-04-03T10:00:00Z", medico, "2026-04-03T10:30:00Z"},
		{"hist-res-003", "hist-sol-006", "2026-04-04T07:00:00Z", medico, "2026-04-04T15:00:00Z"},
		{"hist-res-004", "hist-sol-007", "2026-04-09T08:00:00Z", medico, "2026-04-09T16:00:00Z"},
		{"hist-res-005", "hist-sol-008", "2026-04-06T06:00:00Z", medico, "2026-04-06T09:00:00Z"},
		{"hist-res-006", "hist-sol-009", "2026-04-07T12:30:00Z", medico, "2026-04-07T17:00:00Z"},
		{"hist-res-007", "hist-sol-011", "2026-04-08T06:00:00Z", medico, "2026-04-08T08:30:00Z"},
		{"hist-res-008", "hist-sol-012", "2026-04-08T10:00:00Z", medico, "2026-04-08T11:00:00Z"},
		{"hist-res-009", "hist-sol-013", "2026-04-14T08:00:00Z", medico, "2026-04-14T13:00:00Z"},
		{"hist-res-010", "hist-sol-015", "2026-04-11T08:00:00Z", medico, "2026-04-11T09:00:00Z"},
		{"hist-res-011", "hist-sol-016", "2026-04-17T08:00:00Z", medico, "2026-04-17T15:00:00Z"},
		{"hist-res-012", "hist-sol-017", "2026-04-13T07:00:00Z", medico, "2026-04-13T07:30:00Z"},
		{"hist-res-013", "hist-sol-018", "2026-04-14T06:00:00Z", medico, "2026-04-14T08:00:00Z"},
		{"hist-res-014", "hist-sol-019", "2026-04-15T08:00:00Z", medico, "2026-04-15T15:00:00Z"},
		{"hist-res-015", "hist-sol-020", "2026-04-16T08:00:00Z", medico, "2026-04-16T09:30:00Z"},
	}
	for _, r := range ress {
		var valPor, valEn interface{}
		if r.validadoPor != "" {
			valPor, valEn = r.validadoPor, r.validadoEn
		}
		if _, err := s.db.Exec(`
			INSERT OR IGNORE INTO resultados (id, solicitud_id, laboratorista_id, valores, observacion, registrado_en, validado_por, validado_en)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
			r.id, r.sol, laboratorio, `{"resultado":"registrado (migrado histórico)"}`, "Registro migrado del histórico manual", r.registrado, valPor, valEn,
		); err != nil {
			return fmt.Errorf("sembrar resultado histórico %s: %w", r.id, err)
		}
	}

	// Notifications. On-time means within 2h of fecha_resultado. We keep ~50%
	// on time (8/15) to reflect the AS-IS baseline.
	type noti struct{ id, sol, enviada string }
	notis := []noti{
		{"hist-not-001", "hist-sol-002", "2026-04-06T15:00:00Z"}, // +6h late
		{"hist-not-002", "hist-sol-005", "2026-04-03T10:30:00Z"}, // +0.5h on time
		{"hist-not-003", "hist-sol-006", "2026-04-04T12:00:00Z"}, // +5h late
		{"hist-not-004", "hist-sol-007", "2026-04-09T16:00:00Z"}, // +8h late
		{"hist-not-005", "hist-sol-008", "2026-04-06T07:00:00Z"}, // +1h on time
		{"hist-not-006", "hist-sol-009", "2026-04-07T16:30:00Z"}, // +4h late
		{"hist-not-007", "hist-sol-011", "2026-04-08T07:00:00Z"}, // +1h on time
		{"hist-not-008", "hist-sol-012", "2026-04-08T10:30:00Z"}, // +0.5h on time
		{"hist-not-009", "hist-sol-013", "2026-04-14T14:00:00Z"}, // +6h late
		{"hist-not-010", "hist-sol-015", "2026-04-11T09:00:00Z"}, // +1h on time
		{"hist-not-011", "hist-sol-016", "2026-04-17T18:00:00Z"}, // +10h late
		{"hist-not-012", "hist-sol-017", "2026-04-13T08:00:00Z"}, // +1h on time
		{"hist-not-013", "hist-sol-018", "2026-04-14T07:00:00Z"}, // +1h on time
		{"hist-not-014", "hist-sol-019", "2026-04-15T13:00:00Z"}, // +5h late
		{"hist-not-015", "hist-sol-020", "2026-04-16T09:00:00Z"}, // +1h on time
	}
	for _, n := range notis {
		if _, err := s.db.Exec(`
			INSERT OR IGNORE INTO notificaciones (id, solicitud_id, destinatario_id, canal, tipo, enviada_en, leida_en)
			VALUES (?, ?, ?, 'app', 'result_ready', ?, ?)`,
			n.id, n.sol, medico, n.enviada, n.enviada,
		); err != nil {
			return fmt.Errorf("sembrar notificación histórica %s: %w", n.id, err)
		}
	}

	// Rebuild a complete audit trail from the historical milestone tables.
	return s.rebuildHistoricalTimeline()
}

// rebuildHistoricalTimeline reconstructs the AS-IS audit trail from the
// historical milestone tables. It is safe to run on every boot: historical
// events are replaced and no real or simulated operational events are touched.
func (s *Store) rebuildHistoricalTimeline() error {
	if _, err := s.db.Exec(`
		DELETE FROM eventos
		WHERE entidad = 'solicitud' AND entidad_id LIKE 'hist-sol-%'`); err != nil {
		return fmt.Errorf("limpiar trazabilidad histórica: %w", err)
	}

	var sols []struct {
		ID           string  `db:"id"`
		Estado       string  `db:"estado"`
		Solicitada   *string `db:"fecha_solicitud"`
		Aprobada     *string `db:"fecha_aprobacion"`
		Resultado    *string `db:"fecha_resultado"`
		Entregada    *string `db:"fecha_entrega"`
	}
	if err := s.db.Select(&sols, `
		SELECT id, estado, fecha_solicitud, fecha_aprobacion, fecha_resultado, fecha_entrega
		FROM solicitudes
		WHERE id LIKE 'hist-sol-%'
		ORDER BY fecha_solicitud, id`); err != nil {
		return fmt.Errorf("consultar solicitudes históricas: %w", err)
	}

	var approvals []struct {
		ID        string `db:"id"`
		Solicitud string `db:"solicitud_id"`
		Decision  string `db:"decision"`
		Motivo    string `db:"motivo_codigo"`
		Comentario string `db:"comentario"`
		CreadoEn  string `db:"creado_en"`
	}
	if err := s.db.Select(&approvals, `
		SELECT id, solicitud_id, decision, motivo_codigo, comentario, creado_en
		FROM aprobaciones
		WHERE solicitud_id LIKE 'hist-sol-%'
		ORDER BY creado_en, rowid`); err != nil {
		return fmt.Errorf("consultar aprobaciones históricas: %w", err)
	}

	var results []struct {
		ID          string  `db:"id"`
		Solicitud   string  `db:"solicitud_id"`
		Registrado  string  `db:"registrado_en"`
		ValidadoPor *string `db:"validado_por"`
		ValidadoEn  *string `db:"validado_en"`
	}
	if err := s.db.Select(&results, `
		SELECT id, solicitud_id, registrado_en, validado_por, validado_en
		FROM resultados
		WHERE solicitud_id LIKE 'hist-sol-%'
		ORDER BY registrado_en, rowid`); err != nil {
		return fmt.Errorf("consultar resultados históricos: %w", err)
	}

	sequence := 1
	insertEvent := func(solID, action, actor, previous, next, detail, at string) error {
		var previousPtr, nextPtr *string
		if previous != "" {
			v := previous
			previousPtr = &v
		}
		if next != "" {
			v := next
			nextPtr = &v
		}
		var actorPtr *string
		if actor != "" {
			v := actor
			actorPtr = &v
		}
		eventID := fmt.Sprintf("hist-trace-%03d", sequence)
		sequence++
		_, err := s.db.Exec(`
			INSERT INTO eventos
				(id, entidad, entidad_id, accion, actor_id, estado_anterior, estado_nuevo, detalle, creado_en)
			VALUES (?, 'solicitud', ?, ?, ?, ?, ?, ?, ?)`,
			eventID, solID, action, actorPtr, previousPtr, nextPtr, detail, at,
		)
		return err
	}

	approvalState := make(map[string]string)

	for _, r := range sols {
		if r.Solicitada == nil {
			continue
		}
		if err := insertEvent(r.ID, "created", "user-medico", "", "pending",
			"Solicitud creada desde el histórico AS-IS", *r.Solicitada); err != nil {
			return fmt.Errorf("crear evento histórico de solicitud %s: %w", r.ID, err)
		}

		if r.Estado == "cancelled" {
			if err := insertEvent(r.ID, "state_changed", "user-medico", "pending", "cancelled",
				"Solicitud cancelada antes de aprobación", *r.Solicitada); err != nil {
				return fmt.Errorf("crear evento histórico de cancelación %s: %w", r.ID, err)
			}
		}
	}

	for _, ap := range approvals {
		previous := approvalState[ap.Solicitud]
		if previous == "" {
			previous = "in_review"
		}
		if err := insertEvent(ap.Solicitud, "state_changed", "user-laboratorio", previous, ap.Decision,
			ap.Comentario, ap.CreadoEn); err != nil {
			return fmt.Errorf("crear cambio histórico de aprobación %s: %w", ap.ID, err)
		}
		detail := ap.Comentario
		if detail == "" {
			detail = "Decisión registrada en el histórico migrado"
		}
		if err := insertEvent(ap.Solicitud, "decision", "user-laboratorio", previous, ap.Decision,
			detail, ap.CreadoEn); err != nil {
			return fmt.Errorf("crear decisión histórica %s: %w", ap.ID, err)
		}
		approvalState[ap.Solicitud] = ap.Decision
	}

	for _, res := range results {
		if err := insertEvent(res.Solicitud, "state_changed", "user-laboratorio", "in_progress", "result_recorded",
			"Resultado registrado desde el histórico migrado", res.Registrado); err != nil {
			return fmt.Errorf("crear cambio histórico de resultado %s: %w", res.ID, err)
		}
		if err := insertEvent(res.Solicitud, "result_recorded", "user-laboratorio", "in_progress", "result_recorded",
			"Resultado registrado desde el histórico migrado", res.Registrado); err != nil {
			return fmt.Errorf("crear resultado histórico %s: %w", res.ID, err)
		}
		if res.ValidadoEn != nil {
			actor := "user-medico"
			if res.ValidadoPor != nil {
				actor = *res.ValidadoPor
			}
			if err := insertEvent(res.Solicitud, "result_validated", actor, "", "",
				"Resultado validado desde el histórico migrado", *res.ValidadoEn); err != nil {
				return fmt.Errorf("crear validación histórica %s: %w", res.ID, err)
			}
		}
	}

	for _, r := range sols {
		if r.Entregada != nil {
			if err := insertEvent(r.ID, "state_changed", "user-recepcion", "result_recorded", "delivered",
				"Entrega registrada desde el histórico migrado", *r.Entregada); err != nil {
				return fmt.Errorf("crear entrega histórica %s: %w", r.ID, err)
			}
		}

		at := r.Solicitada
		if r.Entregada != nil {
			at = r.Entregada
		} else if r.Resultado != nil {
			at = r.Resultado
		} else if r.Aprobada != nil {
			at = r.Aprobada
		}
		if at != nil {
			if err := insertEvent(r.ID, "migrated", "user-medico", "", r.Estado,
				"Registro migrado del histórico manual (situación actual)", *at); err != nil {
				return fmt.Errorf("crear evento de migración histórica %s: %w", r.ID, err)
			}
		}
	}

	return nil
}
