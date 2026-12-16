package store

import (
	"context"
	"errors"
	"testing"
	"time"
)

// seedPaciente creates a patient for request tests.
func seedPaciente(t *testing.T, st *Store) Paciente {
	t.Helper()

	p, err := st.CreatePaciente(context.Background(), Paciente{
		Documento: "DOC-" + NewID(),
		Nombre:    "Maria Gomez",
	})
	if err != nil {
		t.Fatalf("create patient: %v", err)
	}
	return p
}

// newSolicitud creates a routine hemogram request for the seeded physician.
func newSolicitud(t *testing.T, st *Store, pacienteID string) Solicitud {
	t.Helper()

	s, err := st.CreateSolicitud(context.Background(), Solicitud{
		PacienteID:   pacienteID,
		MedicoID:     "user-medico",
		TipoExamenID: "exam-hemograma",
		Prioridad:    PrioridadRutina,
	}, "user-medico")
	if err != nil {
		t.Fatalf("create request: %v", err)
	}
	return s
}

// TestCreateSolicitudFreezesSLA pins S9 at the request level: a later policy
// change must not move the due time of an existing request.
func TestCreateSolicitudFreezesSLA(t *testing.T) {
	ctx := context.Background()
	st := newTestStore(t)
	paciente := seedPaciente(t, st)

	solicitud := newSolicitud(t, st, paciente.ID)
	if solicitud.SLAHorasAplicable != 24 {
		t.Fatalf("frozen SLA = %d, want 24", solicitud.SLAHorasAplicable)
	}
	if solicitud.SLAReglaID == nil {
		t.Fatal("frozen request has no SLA rule reference")
	}

	// A stricter policy that takes effect yesterday.
	if _, err := st.CreateSLARegla(ctx, SLARegla{
		TipoExamenID: "exam-hemograma",
		Prioridad:    PrioridadRutina,
		Horas:        12,
		VigenteDesde: time.Now().UTC().Add(-24 * time.Hour).Format(time.RFC3339),
	}, "user-direccion"); err != nil {
		t.Fatalf("create stricter rule: %v", err)
	}

	reloaded, err := st.GetSolicitud(ctx, solicitud.ID)
	if err != nil {
		t.Fatalf("reload request: %v", err)
	}
	if reloaded.SLAHorasAplicable != 24 {
		t.Fatalf("frozen SLA after policy change = %d, want 24", reloaded.SLAHorasAplicable)
	}

	// New requests do use the new policy.
	fresh := newSolicitud(t, st, paciente.ID)
	if fresh.SLAHorasAplicable != 12 {
		t.Fatalf("new request SLA = %d, want 12", fresh.SLAHorasAplicable)
	}
}

// TestSolicitudStateMachine walks the happy path and proves that skipping a
// step is refused.
func TestSolicitudStateMachine(t *testing.T) {
	ctx := context.Background()
	st := newTestStore(t)
	paciente := seedPaciente(t, st)
	solicitud := newSolicitud(t, st, paciente.ID)

	if _, err := st.ChangeSolicitudEstado(ctx, solicitud.ID, EstadoEntregada, "user-laboratorio"); !errors.Is(err, ErrInvalidTransition) {
		t.Fatalf("pending -> delivered error = %v, want ErrInvalidTransition", err)
	}

	steps := []string{EstadoEnRevision, EstadoAprobada, EstadoEnProgreso}
	for _, step := range steps {
		got, err := st.ChangeSolicitudEstado(ctx, solicitud.ID, step, "user-laboratorio")
		if err != nil {
			t.Fatalf("transition to %s: %v", step, err)
		}
		if got.Estado != step {
			t.Fatalf("state = %s, want %s", got.Estado, step)
		}
	}

	// result_recorded cannot be reached by a plain transition: it needs a result.
	if _, err := st.ChangeSolicitudEstado(ctx, solicitud.ID, EstadoResultado, "user-laboratorio"); !errors.Is(err, ErrInvalidTransition) {
		t.Fatalf("direct result_recorded error = %v, want ErrInvalidTransition", err)
	}

	if _, _, err := st.CreateResultado(ctx, solicitud.ID, "user-laboratorio", `{"hemoglobin":13.5}`, ""); err != nil {
		t.Fatalf("record result: %v", err)
	}
	if _, err := st.ChangeSolicitudEstado(ctx, solicitud.ID, EstadoEntregada, "user-laboratorio"); !errors.Is(err, ErrResultNotValidated) {
		t.Fatalf("deliver before validation error = %v, want ErrResultNotValidated", err)
	}
	if _, err := st.ValidateResultado(ctx, solicitud.ID, "user-medico"); err != nil {
		t.Fatalf("validate result: %v", err)
	}
	if _, err := st.ChangeSolicitudEstado(ctx, solicitud.ID, EstadoEntregada, "user-laboratorio"); err != nil {
		t.Fatalf("transition to delivered: %v", err)
	}

	final, err := st.GetSolicitud(ctx, solicitud.ID)
	if err != nil {
		t.Fatalf("reload final: %v", err)
	}
	if final.FechaAprobacion == nil || final.FechaResultado == nil || final.FechaEntrega == nil {
		t.Fatalf("milestone timestamps missing: %+v", final)
	}

	// Every transition is in the audit trail: creation, three moves, the result
	// recording and the delivery.
	timeline, err := st.Timeline(ctx, "solicitud", solicitud.ID)
	if err != nil {
		t.Fatalf("timeline: %v", err)
	}
	if len(timeline) != 6 {
		t.Fatalf("timeline entries = %d, want 6", len(timeline))
	}
	sawResult := false
	for _, e := range timeline {
		if e.Accion == "result_recorded" {
			sawResult = true
		}
	}
	if !sawResult {
		t.Fatal("timeline does not record the result")
	}
}

// TestDecideSolicitudApproves proves the decision and the state change are one
// atomic unit and that a decision needs a reason when it is not an approval.
func TestDecideSolicitudApproves(t *testing.T) {
	ctx := context.Background()
	st := newTestStore(t)
	paciente := seedPaciente(t, st)
	solicitud := newSolicitud(t, st, paciente.ID)

	if _, err := st.ChangeSolicitudEstado(ctx, solicitud.ID, EstadoEnRevision, "user-laboratorio"); err != nil {
		t.Fatalf("move to review: %v", err)
	}

	updated, aprobacion, err := st.DecideSolicitud(ctx, solicitud.ID, "user-laboratorio", EstadoAprobada, "", "sample received")
	if err != nil {
		t.Fatalf("approve: %v", err)
	}
	if updated.Estado != EstadoAprobada {
		t.Fatalf("state = %s, want approved", updated.Estado)
	}
	if updated.FechaAprobacion == nil {
		t.Fatal("approval timestamp was not stamped")
	}
	if aprobacion.SolicitudID != solicitud.ID || aprobacion.Decision != EstadoAprobada {
		t.Fatalf("unexpected approval row: %+v", aprobacion)
	}

	// A second decision from approved is refused.
	if _, _, err := st.DecideSolicitud(ctx, solicitud.ID, "user-laboratorio", EstadoRechazada, "bad", ""); !errors.Is(err, ErrInvalidTransition) {
		t.Fatalf("second decision error = %v, want ErrInvalidTransition", err)
	}

	// The trail reads in the order things happened: creation first, decision
	// last, even though they share a one-second timestamp.
	timeline, err := st.Timeline(ctx, "solicitud", solicitud.ID)
	if err != nil {
		t.Fatalf("timeline: %v", err)
	}
	if len(timeline) < 3 {
		t.Fatalf("timeline entries = %d, want at least 3", len(timeline))
	}
	if timeline[0].Accion != "created" {
		t.Fatalf("first event = %q, want created", timeline[0].Accion)
	}
	if timeline[len(timeline)-1].Accion != "decision" {
		t.Fatalf("last event = %q, want decision", timeline[len(timeline)-1].Accion)
	}
}

// TestDecideSolicitudRequiresReasonWhenObserving pins the business rule that an
// observation or rejection must say why.
func TestDecideSolicitudRequiresReasonWhenObserving(t *testing.T) {
	ctx := context.Background()
	st := newTestStore(t)
	paciente := seedPaciente(t, st)
	solicitud := newSolicitud(t, st, paciente.ID)

	if _, err := st.ChangeSolicitudEstado(ctx, solicitud.ID, EstadoEnRevision, "user-laboratorio"); err != nil {
		t.Fatalf("move to review: %v", err)
	}
	if _, _, err := st.DecideSolicitud(ctx, solicitud.ID, "user-laboratorio", EstadoObservada, "", ""); err == nil {
		t.Fatal("observing without a reason was accepted")
	}

	updated, _, err := st.DecideSolicitud(ctx, solicitud.ID, "user-laboratorio", EstadoObservada, "incomplete_data", "missing fasting confirmation")
	if err != nil {
		t.Fatalf("observe with reason: %v", err)
	}
	if updated.Estado != EstadoObservada {
		t.Fatalf("state = %s, want observed", updated.Estado)
	}
	// An observed request can go back to review.
	if _, err := st.ChangeSolicitudEstado(ctx, solicitud.ID, EstadoEnRevision, "user-laboratorio"); err != nil {
		t.Fatalf("observed -> in_review: %v", err)
	}
}
