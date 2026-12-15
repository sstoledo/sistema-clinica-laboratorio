package store

import (
	"context"
	"testing"
	"time"
)

// seedFixture inserts a small, fully known set of requests so the indicator
// arithmetic can be asserted exactly instead of "looks reasonable".
//
//	r1 routine 24h SLA: 24h cycle  -> on time, notified in 1h, delivered
//	r2 routine 24h SLA: 36h cycle  -> late,     notified in 3h
//	r3 urgent  4h  SLA:  4h cycle  -> on time,  not notified
//	r4 routine: cancelled before approval
//	r5 routine: repetition of r1, still pending
func seedFixture(t *testing.T, st *Store) {
	t.Helper()
	ctx := context.Background()
	paciente := seedPaciente(t, st)

	insert := func(query string, args ...any) {
		t.Helper()
		if _, err := st.DB().ExecContext(ctx, query, args...); err != nil {
			t.Fatalf("fixture insert: %v", err)
		}
	}

	const sol = `
		INSERT INTO solicitudes (id, codigo, paciente_id, medico_id, tipo_examen_id,
		                         prioridad, estado, observaciones, sla_horas_aplicable,
		                         repeticion_de, escenario, fecha_solicitud,
		                         fecha_aprobacion, fecha_resultado, fecha_entrega, creado_en)
		VALUES (?, ?, ?, 'user-medico', ?, ?, ?, '', ?, ?, 'real', ?, ?, ?, ?, ?)`

	insert(sol, "r1", "SOL-1", paciente.ID, "exam-hemograma", "routine", "delivered", 24, nil,
		"2026-01-01T08:00:00Z", "2026-01-01T10:00:00Z", "2026-01-02T08:00:00Z", "2026-01-02T09:00:00Z", "2026-01-01T08:00:00Z")
	insert(sol, "r2", "SOL-2", paciente.ID, "exam-hemograma", "routine", "result_recorded", 24, nil,
		"2026-01-03T08:00:00Z", "2026-01-03T09:00:00Z", "2026-01-04T20:00:00Z", nil, "2026-01-03T08:00:00Z")
	insert(sol, "r3", "SOL-3", paciente.ID, "exam-glucosa", "urgent", "result_recorded", 4, nil,
		"2026-01-05T08:00:00Z", "2026-01-05T09:00:00Z", "2026-01-05T12:00:00Z", nil, "2026-01-05T08:00:00Z")
	insert(sol, "r4", "SOL-4", paciente.ID, "exam-orina", "routine", "cancelled", 24, nil,
		"2026-01-06T08:00:00Z", nil, nil, nil, "2026-01-06T08:00:00Z")
	insert(sol, "r5", "SOL-5", paciente.ID, "exam-hemograma", "routine", "pending", 24, "r1",
		"2026-01-07T08:00:00Z", nil, nil, nil, "2026-01-07T08:00:00Z")

	const res = `
		INSERT INTO resultados (id, solicitud_id, laboratorista_id, valores, observacion, registrado_en)
		VALUES (?, ?, 'user-laboratorio', '{}', '', ?)`
	insert(res, "res1", "r1", "2026-01-02T08:00:00Z")
	insert(res, "res2", "r2", "2026-01-04T20:00:00Z")
	insert(res, "res3", "r3", "2026-01-05T12:00:00Z")

	const noti = `
		INSERT INTO notificaciones (id, solicitud_id, destinatario_id, canal, tipo, enviada_en)
		VALUES (?, ?, 'user-medico', 'app', 'result_ready', ?)`
	insert(noti, "n1", "r1", "2026-01-02T09:00:00Z")
	insert(noti, "n2", "r2", "2026-01-04T23:00:00Z")

	const apr = `
		INSERT INTO aprobaciones (id, solicitud_id, aprobador_id, decision, motivo_codigo, comentario, creado_en)
		VALUES (?, ?, 'user-laboratorio', ?, ?, '', ?)`
	insert(apr, "a1", "r1", "approved", "", "2026-01-01T10:00:00Z")
	insert(apr, "a2", "r2", "observed", "incomplete_data", "2026-01-03T09:00:00Z")
	insert(apr, "a3", "r4", "rejected", "duplicate", "2026-01-06T09:00:00Z")
}

func january(t *testing.T) Periodo {
	t.Helper()
	return Periodo{
		Desde:     time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		Hasta:     time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC),
		Escenario: "real",
	}
}

func indicator(t *testing.T, rep Reporte, key string) IndicadorValor {
	t.Helper()
	for _, iv := range rep.Indicadores {
		if iv.Indicador == key {
			return iv
		}
	}
	t.Fatalf("indicator %s missing from report", key)
	return IndicadorValor{}
}

// TestReporteDesempenoComputesIndicators asserts the arithmetic of every
// indicator against a fixture whose expected values are known by hand.
func TestReporteDesempenoComputesIndicators(t *testing.T) {
	ctx := context.Background()
	st := newTestStore(t)
	seedFixture(t, st)

	rep, err := st.ReporteDesempeno(ctx, january(t))
	if err != nil {
		t.Fatalf("report: %v", err)
	}

	if rep.Volumen.Solicitudes != 5 || rep.Volumen.ConResultado != 3 ||
		rep.Volumen.Entregadas != 1 || rep.Volumen.Canceladas != 1 {
		t.Fatalf("volume = %+v", rep.Volumen)
	}

	cases := []struct {
		key     string
		want    float64
		muestra int
		cumple  bool
	}{
		{"ciclo_horas", 21.3, 3, true},       // (24+36+4)/3, target <= 24
		{"cumplimiento_pct", 66.7, 3, false}, // 2 of 3 on time, target >= 90
		{"duplicados_pct", 20.0, 5, false},   // 1 cancelled of 5, target <= 2
		{"notificacion_pct", 33.3, 3, false}, // 1 of 3 notified within 2h, target >= 95
		{"urgentes_pct", 100.0, 1, true},     // 1 of 1 urgent on time, target >= 95
		{"retrabajo_pct", 20.0, 5, false},    // 1 repetition of 5, target <= 2
	}

	for _, c := range cases {
		iv := indicator(t, rep, c.key)
		if iv.Calculado == nil {
			t.Fatalf("%s has no computed value", c.key)
		}
		if *iv.Calculado != c.want {
			t.Errorf("%s = %v, want %v", c.key, *iv.Calculado, c.want)
		}
		if iv.Muestra != c.muestra {
			t.Errorf("%s muestra = %d, want %d", c.key, iv.Muestra, c.muestra)
		}
		if iv.CumpleMeta == nil || *iv.CumpleMeta != c.cumple {
			t.Errorf("%s cumple_meta = %v, want %v", c.key, iv.CumpleMeta, c.cumple)
		}
		if iv.Base == 0 || iv.Meta == 0 {
			t.Errorf("%s lost its baseline or target: %+v", c.key, iv)
		}
		if iv.Definicion == "" {
			t.Errorf("%s has no operational definition", c.key)
		}
	}
}

// TestReporteAprobacionesAndProductividad checks the secondary blocks the report
// shows next to the indicators.
func TestReporteAprobacionesAndProductividad(t *testing.T) {
	ctx := context.Background()
	st := newTestStore(t)
	seedFixture(t, st)

	rep, err := st.ReporteDesempeno(ctx, january(t))
	if err != nil {
		t.Fatalf("report: %v", err)
	}

	a := rep.Aprobaciones
	if a.Total != 3 || a.Aprobadas != 1 || a.Observadas != 1 || a.Rechazadas != 1 {
		t.Fatalf("approvals = %+v", a)
	}
	if a.TasaObservacionPct != 33.3 || a.TasaRechazoPct != 33.3 {
		t.Fatalf("approval rates = %v / %v", a.TasaObservacionPct, a.TasaRechazoPct)
	}
	if a.TiempoPromedioHoras != 1.3 || a.ConTiempoDeAprobacion != 3 {
		t.Fatalf("approval time = %v over %d", a.TiempoPromedioHoras, a.ConTiempoDeAprobacion)
	}

	var laboratorio *Productividad
	for i := range rep.Productividad {
		if rep.Productividad[i].UsuarioID == "user-laboratorio" {
			laboratorio = &rep.Productividad[i]
		}
	}
	if laboratorio == nil {
		t.Fatal("laboratory user missing from productivity")
	}
	if laboratorio.ResultadosRegistrados != 3 {
		t.Fatalf("registered results = %d, want 3", laboratorio.ResultadosRegistrados)
	}

	if rep.PorEstado["cancelled"] != 1 || rep.PorEstado["pending"] != 1 {
		t.Fatalf("states = %+v", rep.PorEstado)
	}
}

// TestReporteEmptyPeriodHasNoFabricatedValues proves an empty period reports
// "no sample" instead of zero, which would look like a perfect result.
func TestReporteEmptyPeriodHasNoFabricatedValues(t *testing.T) {
	ctx := context.Background()
	st := newTestStore(t)

	rep, err := st.ReporteDesempeno(ctx, Periodo{
		Desde:     time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC),
		Hasta:     time.Date(2030, 2, 1, 0, 0, 0, 0, time.UTC),
		Escenario: "real",
	})
	if err != nil {
		t.Fatalf("report: %v", err)
	}
	for _, iv := range rep.Indicadores {
		if iv.Calculado != nil {
			t.Fatalf("%s invented a value %v with no sample", iv.Indicador, *iv.Calculado)
		}
		if iv.Muestra != 0 {
			t.Fatalf("%s muestra = %d, want 0", iv.Indicador, iv.Muestra)
		}
	}
	if rep.Volumen.Solicitudes != 0 {
		t.Fatalf("volume of empty period = %+v", rep.Volumen)
	}
}

// TestReporteIgnoresOtherScenario proves the simulated scenario never leaks into
// the real report, which is the whole point of labelling it.
func TestReporteIgnoresOtherScenario(t *testing.T) {
	ctx := context.Background()
	st := newTestStore(t)
	seedFixture(t, st)

	// One simulated request in the same period.
	if _, err := st.DB().ExecContext(ctx, `
		INSERT INTO solicitudes (id, codigo, paciente_id, medico_id, tipo_examen_id,
		                         prioridad, estado, observaciones, sla_horas_aplicable,
		                         escenario, fecha_solicitud, creado_en)
		VALUES ('sim1', 'SIM-1', (SELECT id FROM pacientes LIMIT 1), 'user-medico',
		        'exam-hemograma', 'routine', 'pending', '', 24, 'simulated',
		        '2026-01-08T08:00:00Z', '2026-01-08T08:00:00Z')`); err != nil {
		t.Fatalf("insert simulated request: %v", err)
	}

	real, err := st.ReporteDesempeno(ctx, january(t))
	if err != nil {
		t.Fatalf("real report: %v", err)
	}
	if real.Volumen.Solicitudes != 5 {
		t.Fatalf("real volume = %d, want 5 (simulated must not leak)", real.Volumen.Solicitudes)
	}

	simulated := january(t)
	simulated.Escenario = "simulated"
	sim, err := st.ReporteDesempeno(ctx, simulated)
	if err != nil {
		t.Fatalf("simulated report: %v", err)
	}
	if sim.Volumen.Solicitudes != 1 {
		t.Fatalf("simulated volume = %d, want 1", sim.Volumen.Solicitudes)
	}
}
