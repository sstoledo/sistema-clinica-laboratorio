package store

import (
	"context"
	"testing"
	"time"
)

// panelClock is the fixed instant every panel assertion is made against.
var panelClock = time.Date(2026, 1, 10, 12, 0, 0, 0, time.UTC)

// seedPanelFixture builds a backlog whose elapsed hours are known by hand
// relative to panelClock. Default alert window is 4 h.
//
//	G  pending        24 h SLA, requested 20 Dec      -> long breached, outside the period
//	A  result_recorded 24 h SLA, requested 30 h ago   -> breached by 6 h, result unvalidated
//	B  in_review       24 h SLA, requested 22 h ago   -> 2 h left, awaiting approval
//	C  pending         24 h SLA, requested  5 h ago   -> 19 h left, outside the alert window
//	F  pending          4 h SLA, requested  2 h ago   -> 2 h left (urgent SLAs enter earlier)
//	D  delivered       24 h SLA, requested 40 h ago   -> terminal, never in the risk list
//	E  pending (simulated)                            -> other scenario, never in the real panel
func seedPanelFixture(t *testing.T, st *Store) {
	t.Helper()
	ctx := context.Background()
	paciente := seedPaciente(t, st)

	insert := func(query string, args ...any) {
		t.Helper()
		if _, err := st.DB().ExecContext(ctx, query, args...); err != nil {
			t.Fatalf("panel fixture: %v", err)
		}
	}

	const sol = `
		INSERT INTO solicitudes (id, codigo, paciente_id, medico_id, tipo_examen_id,
		                         prioridad, estado, observaciones, sla_horas_aplicable,
		                         escenario, fecha_solicitud, fecha_resultado, creado_en)
		VALUES (?, ?, ?, 'user-medico', 'exam-hemograma', ?, ?, '', ?, ?, ?, ?, ?)`

	insert(sol, "g", "SOL-G", paciente.ID, "routine", "pending", 24, "real",
		"2025-12-20T12:00:00Z", nil, "2025-12-20T12:00:00Z")
	insert(sol, "a", "SOL-A", paciente.ID, "routine", EstadoResultado, 24, "real",
		"2026-01-09T06:00:00Z", "2026-01-09T20:00:00Z", "2026-01-09T06:00:00Z")
	insert(sol, "b", "SOL-B", paciente.ID, "routine", EstadoEnRevision, 24, "real",
		"2026-01-09T14:00:00Z", nil, "2026-01-09T14:00:00Z")
	insert(sol, "c", "SOL-C", paciente.ID, "routine", EstadoPendiente, 24, "real",
		"2026-01-10T07:00:00Z", nil, "2026-01-10T07:00:00Z")
	insert(sol, "f", "SOL-F", paciente.ID, "urgent", EstadoPendiente, 4, "real",
		"2026-01-10T10:00:00Z", nil, "2026-01-10T10:00:00Z")
	insert(sol, "d", "SOL-D", paciente.ID, "routine", EstadoEntregada, 24, "real",
		"2026-01-08T20:00:00Z", "2026-01-09T00:00:00Z", "2026-01-08T20:00:00Z")
	insert(sol, "e", "SOL-E", paciente.ID, "routine", EstadoPendiente, 24, "simulated",
		"2026-01-09T02:00:00Z", nil, "2026-01-09T02:00:00Z")

	// One result on A, never validated.
	insert(`INSERT INTO resultados (id, solicitud_id, laboratorista_id, valores, observacion, registrado_en)
	        VALUES ('res-a', 'a', 'user-laboratorio', '{}', '', '2026-01-09T20:00:00Z')`)

	const act = `
		INSERT INTO actividades (id, titulo, responsable_id, estado, fecha_limite, creado_en)
		VALUES (?, ?, 'user-laboratorio', ?, ?, '2026-01-01T08:00:00Z')`
	insert(act, "act-late", "Review calibration log", "pending", "2026-01-10T09:00:00Z")
	insert(act, "act-done", "Old finished task", "done", "2026-01-09T09:00:00Z")
	insert(act, "act-future", "Prepare monthly report", "in_progress", "2026-01-10T18:00:00Z")
}

func panelJanuary() Periodo {
	return Periodo{
		Desde:     time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		Hasta:     time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC),
		Escenario: "real",
	}
}

// TestPanelListsRiskAndBacklog pins the panel's two halves: the action list
// ordered by least time left, and the counters that prove the period report and
// the live backlog answer different questions.
func TestPanelListsRiskAndBacklog(t *testing.T) {
	ctx := context.Background()
	st := newTestStore(t)
	seedPanelFixture(t, st)

	panel, err := st.panelAt(ctx, panelJanuary(), "user-medico", panelClock)
	if err != nil {
		t.Fatalf("panel: %v", err)
	}

	if panel.UmbralHoras != 4 {
		t.Fatalf("umbral = %d, want 4", panel.UmbralHoras)
	}

	// G, A, B and F are inside the window; C is not, D is terminal, E is another
	// scenario. The most negative hours-left comes first.
	want := []struct {
		id       string
		restante float64
		vencida  bool
	}{
		{"g", -480.0, true}, // 20 Dec 12:00 -> 10 Jan 12:00 = 504 h elapsed, 24 h SLA
		{"a", -6.0, true},
		{"b", 2.0, false},
		{"f", 2.0, false},
	}
	if len(panel.EnRiesgo) != len(want) {
		t.Fatalf("risk list = %d rows, want %d: %+v", len(panel.EnRiesgo), len(want), panel.EnRiesgo)
	}
	for i, w := range want {
		row := panel.EnRiesgo[i]
		if row.ID != w.id {
			t.Errorf("risk[%d] = %s, want %s", i, row.ID, w.id)
		}
		if row.HorasRestantes != w.restante {
			t.Errorf("risk[%d] (%s) restante = %v, want %v", i, row.ID, row.HorasRestantes, w.restante)
		}
		if row.Vencida != w.vencida {
			t.Errorf("risk[%d] (%s) vencida = %v, want %v", i, row.ID, row.Vencida, w.vencida)
		}
		if row.Paciente == "" {
			t.Errorf("risk[%d] (%s) has no patient name", i, row.ID)
		}
	}

	totals := panel.Totales
	if totals.SLAEnRiesgo != 4 || totals.SLAVencidas != 2 {
		t.Errorf("sla en riesgo/vencidas = %d/%d, want 4/2", totals.SLAEnRiesgo, totals.SLAVencidas)
	}
	if totals.AprobacionesPendientes != 1 {
		t.Errorf("approvals pending = %d, want 1", totals.AprobacionesPendientes)
	}
	if totals.PorEntregar != 1 {
		t.Errorf("awaiting delivery = %d, want 1", totals.PorEntregar)
	}
	if totals.ResultadosSinValidar != 1 {
		t.Errorf("unvalidated results = %d, want 1", totals.ResultadosSinValidar)
	}

	// Overdue activities: only the unfinished one.
	if len(panel.ActividadesVencidas) != 1 || panel.ActividadesVencidas[0].ID != "act-late" {
		t.Fatalf("overdue activities = %+v", panel.ActividadesVencidas)
	}
	if panel.ActividadesVencidas[0].HorasRetraso != 3.0 {
		t.Errorf("delay = %v, want 3", panel.ActividadesVencidas[0].HorasRetraso)
	}
	if totals.ActividadesVencidas != 1 {
		t.Errorf("counted overdue activities = %d, want 1", totals.ActividadesVencidas)
	}

	// The report inside the panel is period-scoped: the five real January
	// requests. G (December) and E (simulated) are excluded, even though G is in
	// the backlog right now — that is the whole point of keeping both scopes.
	if panel.Reporte.Volumen.Solicitudes != 5 {
		t.Errorf("period volume = %d, want 5", panel.Reporte.Volumen.Solicitudes)
	}
	if _, ok := panel.Reporte.PorEstado[EstadoResultado]; !ok {
		t.Errorf("period states lost result_recorded: %+v", panel.Reporte.PorEstado)
	}
}

// TestPanelHonoursAlertThreshold proves the window is configuration, not a
// constant baked into the query.
func TestPanelHonoursAlertThreshold(t *testing.T) {
	ctx := context.Background()
	st := newTestStore(t)
	seedPanelFixture(t, st)

	if _, err := st.DB().ExecContext(ctx,
		`UPDATE config SET valor = '1' WHERE clave = 'panel_alerta_horas'`); err != nil {
		t.Fatalf("configure threshold: %v", err)
	}

	panel, err := st.panelAt(ctx, panelJanuary(), "user-medico", panelClock)
	if err != nil {
		t.Fatalf("panel: %v", err)
	}
	if panel.UmbralHoras != 1 {
		t.Fatalf("umbral = %d, want 1", panel.UmbralHoras)
	}
	// A 1 h window keeps only the breached requests.
	if len(panel.EnRiesgo) != 2 || panel.EnRiesgo[0].ID != "g" || panel.EnRiesgo[1].ID != "a" {
		t.Fatalf("risk list with a 1 h window = %+v", panel.EnRiesgo)
	}
}
