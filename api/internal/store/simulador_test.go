package store

import (
	"context"
	"testing"
	"time"
)

func simulacionBase() ParametrosSimulacion {
	return ParametrosSimulacion{
		Semilla: 42,
		N:       200,
		Desde:   time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		Dias:    31,
	}
}

// TestSimulacionEsDeterminista proves the same seed reproduces the same figures.
// Without it the defence could not be repeated in front of the jury.
func TestSimulacionEsDeterminista(t *testing.T) {
	ctx := context.Background()
	st := newTestStore(t)

	primera, err := st.SimularEscenario(ctx, simulacionBase())
	if err != nil {
		t.Fatalf("first simulation: %v", err)
	}
	reporte1, err := st.ReporteDesempeno(ctx, Periodo{
		Desde:     simulacionBase().Desde,
		Hasta:     simulacionBase().Desde.AddDate(0, 0, 31),
		Escenario: "simulated",
	})
	if err != nil {
		t.Fatalf("first report: %v", err)
	}

	segunda, err := st.SimularEscenario(ctx, simulacionBase())
	if err != nil {
		t.Fatalf("second simulation: %v", err)
	}
	reporte2, err := st.ReporteDesempeno(ctx, Periodo{
		Desde:     simulacionBase().Desde,
		Hasta:     simulacionBase().Desde.AddDate(0, 0, 31),
		Escenario: "simulated",
	})
	if err != nil {
		t.Fatalf("second report: %v", err)
	}

	if primera != segunda {
		t.Fatalf("summary differs between runs:\n %+v\n %+v", primera, segunda)
	}
	// Regeneration replaces the scenario instead of appending to it.
	if segunda.Solicitudes != 200 {
		t.Fatalf("requests after regeneration = %d, want 200", segunda.Solicitudes)
	}
	var filas int
	if err := st.DB().Get(&filas, `SELECT COUNT(*) FROM solicitudes WHERE escenario = 'simulated'`); err != nil {
		t.Fatalf("count simulated: %v", err)
	}
	if filas != 200 {
		t.Fatalf("simulated rows = %d, want 200", filas)
	}

	for _, iv1 := range reporte1.Indicadores {
		iv2 := indicator(t, reporte2, iv1.Indicador)
		if (iv1.Calculado == nil) != (iv2.Calculado == nil) {
			t.Fatalf("%s: nil mismatch between runs", iv1.Indicador)
		}
		if iv1.Calculado != nil && *iv1.Calculado != *iv2.Calculado {
			t.Fatalf("%s = %v then %v", iv1.Indicador, *iv1.Calculado, *iv2.Calculado)
		}
		if iv1.Muestra != iv2.Muestra {
			t.Fatalf("%s sample = %d then %d", iv1.Indicador, iv1.Muestra, iv2.Muestra)
		}
	}
}

// TestSimulacionCumpleMetasConResiduo is the core of S12: the generated TO-BE
// period must reach every target while still showing that the process is not
// perfect. A simulation at 100 % would be a fantasy nobody believes.
func TestSimulacionCumpleMetasConResiduo(t *testing.T) {
	ctx := context.Background()
	st := newTestStore(t)

	if _, err := st.SimularEscenario(ctx, simulacionBase()); err != nil {
		t.Fatalf("simulate: %v", err)
	}
	rep, err := st.ReporteDesempeno(ctx, Periodo{
		Desde:     simulacionBase().Desde,
		Hasta:     simulacionBase().Desde.AddDate(0, 0, 31),
		Escenario: "simulated",
	})
	if err != nil {
		t.Fatalf("report: %v", err)
	}

	for _, iv := range rep.Indicadores {
		if iv.Calculado == nil {
			t.Fatalf("%s has no value: the scenario produced no sample", iv.Indicador)
		}
		if iv.CumpleMeta == nil || !*iv.CumpleMeta {
			t.Errorf("%s = %v does not reach its target %v", iv.Indicador, *iv.Calculado, iv.Meta)
		}
		if iv.Muestra == 0 {
			t.Errorf("%s reports a value with an empty sample", iv.Indicador)
		}
	}

	// Residue: the percentages that must not be perfect, because a real process
	// never is. A perfect number would be the first thing a jury challenges.
	for _, clave := range []string{"cumplimiento_pct", "notificacion_pct", "urgentes_pct"} {
		iv := indicator(t, rep, clave)
		if *iv.Calculado >= 100 {
			t.Errorf("%s = %v is perfect, which the simulation must not claim", clave, *iv.Calculado)
		}
		if *iv.Calculado < iv.Meta {
			t.Errorf("%s = %v fell below its target %v", clave, *iv.Calculado, iv.Meta)
		}
	}
	// And the low-is-better ones must be strictly above zero for the same reason.
	for _, clave := range []string{"duplicados_pct", "retrabajo_pct"} {
		iv := indicator(t, rep, clave)
		if *iv.Calculado <= 0 {
			t.Errorf("%s = %v claims a process with no loss at all", clave, *iv.Calculado)
		}
	}

	// The comparison the defence turns on: baseline strictly worse than target.
	for _, iv := range rep.Indicadores {
		if iv.Sentido == "lower_is_better" && iv.Base <= iv.Meta {
			t.Errorf("%s baseline %v is not worse than target %v", iv.Indicador, iv.Base, iv.Meta)
		}
		if iv.Sentido == "higher_is_better" && iv.Base >= iv.Meta {
			t.Errorf("%s baseline %v is not worse than target %v", iv.Indicador, iv.Base, iv.Meta)
		}
	}
}

// TestSimulacionNoTocaDatosReales proves regenerating the scenario leaves the
// real operation untouched, which is what makes the button safe to press.
func TestSimulacionNoTocaDatosReales(t *testing.T) {
	ctx := context.Background()
	st := newTestStore(t)
	paciente := seedPaciente(t, st)
	real := newSolicitud(t, st, paciente.ID)

	var realesAntes int
	if err := st.DB().Get(&realesAntes, `SELECT COUNT(*) FROM solicitudes WHERE escenario = 'real'`); err != nil {
		t.Fatalf("count real before: %v", err)
	}

	if _, err := st.SimularEscenario(ctx, simulacionBase()); err != nil {
		t.Fatalf("simulate: %v", err)
	}
	if _, err := st.SimularEscenario(ctx, simulacionBase()); err != nil {
		t.Fatalf("simulate again: %v", err)
	}

	if _, err := st.GetSolicitud(ctx, real.ID); err != nil {
		t.Fatalf("real request disappeared: %v", err)
	}
	var reales int
	if err := st.DB().Get(&reales, `SELECT COUNT(*) FROM solicitudes WHERE escenario = 'real'`); err != nil {
		t.Fatalf("count real: %v", err)
	}
	if reales != realesAntes {
		t.Fatalf("real requests = %d, want %d (unchanged by simulation)", reales, realesAntes)
	}

	// The real report must not see any simulated row. The window is deliberately
	// wide: the real request and the migrated history are at different dates, so
	// a narrow window would prove nothing.
	rep, err := st.ReporteDesempeno(ctx, Periodo{
		Desde:     time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC),
		Hasta:     time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC),
		Escenario: "real",
	})
	if err != nil {
		t.Fatalf("real report: %v", err)
	}
	if rep.Volumen.Solicitudes != realesAntes {
		t.Fatalf("real report volume = %d, want %d", rep.Volumen.Solicitudes, realesAntes)
	}
}

// TestSimulacionValidaParametros keeps the HTTP layer honest: bad parameters are
// a caller error, not a server failure.
func TestSimulacionValidaParametros(t *testing.T) {
	ctx := context.Background()
	st := newTestStore(t)

	casos := []ParametrosSimulacion{
		{Semilla: 1, N: 0, Desde: time.Now(), Dias: 30},
		{Semilla: 1, N: 200, Desde: time.Now(), Dias: 0},
		{Semilla: 1, N: 200, Dias: 30},
	}
	for i, p := range casos {
		if _, err := st.SimularEscenario(ctx, p); err == nil {
			t.Fatalf("case %d was accepted", i)
		}
	}
}

// eventoSimulado is one audit row, read back exactly as the timeline shows it.
type eventoSimulado struct {
	EntidadID      string  `db:"entidad_id"`
	Accion         string  `db:"accion"`
	EstadoAnterior *string `db:"estado_anterior"`
	EstadoNuevo    *string `db:"estado_nuevo"`
	CreadoEn       string  `db:"creado_en"`
}

// TestSimulacionTimelineEsCoherente pins the audit trail the generated scenario
// writes. A jury can open any simulated request and follow its timeline, so it
// must read as a real history: legal transitions only, in chronological order,
// starting at pending and ending at the stored state. Two bugs were caught by
// exactly this inspection and are now impossible to reintroduce silently.
func TestSimulacionTimelineEsCoherente(t *testing.T) {
	ctx := context.Background()
	st := newTestStore(t)
	if _, err := st.SimularEscenario(ctx, simulacionBase()); err != nil {
		t.Fatalf("simulate: %v", err)
	}

	var eventos []eventoSimulado
	if err := st.DB().SelectContext(ctx, &eventos, `
		SELECT e.entidad_id, e.accion, e.estado_anterior, e.estado_nuevo, e.creado_en
		FROM eventos e
		JOIN solicitudes s ON s.id = e.entidad_id
		WHERE e.entidad = 'solicitud' AND s.escenario = 'simulated'
		ORDER BY e.entidad_id, e.creado_en, e.rowid`); err != nil {
		t.Fatalf("read events: %v", err)
	}
	if len(eventos) == 0 {
		t.Fatal("the scenario wrote no audit trail")
	}

	actual := map[string]string{}
	ultimo := map[string]string{}
	for _, e := range eventos {
		estado, abierto := actual[e.EntidadID]

		if e.Accion == "created" {
			if abierto {
				t.Fatalf("%s: second created event", e.EntidadID)
			}
			if e.EstadoNuevo == nil || *e.EstadoNuevo != EstadoPendiente {
				t.Fatalf("%s: created with state %v, want %s", e.EntidadID, e.EstadoNuevo, EstadoPendiente)
			}
			actual[e.EntidadID] = EstadoPendiente
			ultimo[e.EntidadID] = e.CreadoEn
			continue
		}
		if !abierto {
			t.Fatalf("%s: %s before created", e.EntidadID, e.Accion)
		}
		// Timestamps are second-precision UTC strings, so plain string order is
		// chronological order.
		if e.CreadoEn < ultimo[e.EntidadID] {
			t.Fatalf("%s: %s at %s precedes the previous event at %s",
				e.EntidadID, e.Accion, e.CreadoEn, ultimo[e.EntidadID])
		}

		switch e.Accion {
		case "decision", "state_changed", "result_recorded":
			if e.EstadoAnterior == nil || *e.EstadoAnterior != estado {
				t.Fatalf("%s: %s leaves %v, but the request is %s",
					e.EntidadID, e.Accion, e.EstadoAnterior, estado)
			}
			if e.EstadoNuevo == nil {
				t.Fatalf("%s: %s has no target state", e.EntidadID, e.Accion)
			}
			if !CanTransition(estado, *e.EstadoNuevo) {
				t.Fatalf("%s: illegal transition %s -> %s", e.EntidadID, estado, *e.EstadoNuevo)
			}
			estado = *e.EstadoNuevo
		case "result_validated":
			// A signature, not a state change.
		default:
			t.Fatalf("%s: unknown action %s", e.EntidadID, e.Accion)
		}
		actual[e.EntidadID] = estado
		ultimo[e.EntidadID] = e.CreadoEn
	}

	var solicitadas []struct {
		ID     string `db:"id"`
		Estado string `db:"estado"`
	}
	if err := st.DB().SelectContext(ctx, &solicitadas,
		`SELECT id, estado FROM solicitudes WHERE escenario = 'simulated'`); err != nil {
		t.Fatalf("read requests: %v", err)
	}
	if len(solicitadas) != 200 {
		t.Fatalf("requests = %d, want 200", len(solicitadas))
	}
	for _, s := range solicitadas {
		if actual[s.ID] != s.Estado {
			t.Errorf("%s: timeline ends at %q, the row says %q", s.ID, actual[s.ID], s.Estado)
		}
	}
}

// TestSimulacionRetrabajoApuntaAlPasado proves a repetition always references a
// request that already existed: the original is chosen by timestamp, not by plan
// index, and the generated codes follow the same chronological order.
func TestSimulacionRetrabajoApuntaAlPasado(t *testing.T) {
	ctx := context.Background()
	st := newTestStore(t)
	if _, err := st.SimularEscenario(ctx, simulacionBase()); err != nil {
		t.Fatalf("simulate: %v", err)
	}

	var repeticiones int
	if err := st.DB().GetContext(ctx, &repeticiones,
		`SELECT COUNT(*) FROM solicitudes WHERE escenario = 'simulated' AND repeticion_de IS NOT NULL`); err != nil {
		t.Fatalf("count repetitions: %v", err)
	}
	if repeticiones == 0 {
		t.Fatal("the scenario produced no repetition, so rework would read as zero")
	}

	var imposibles int
	if err := st.DB().GetContext(ctx, &imposibles, `
		SELECT COUNT(*)
		FROM solicitudes s
		JOIN solicitudes o ON o.id = s.repeticion_de
		WHERE s.escenario = 'simulated'
		  AND (o.escenario <> 'simulated' OR o.fecha_solicitud > s.fecha_solicitud)`); err != nil {
		t.Fatalf("check repetitions: %v", err)
	}
	if imposibles != 0 {
		t.Fatalf("%d repetitions point at a request that did not exist yet", imposibles)
	}
}
