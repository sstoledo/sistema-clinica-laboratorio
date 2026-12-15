package store

import (
	"context"
	"errors"
	"testing"
)

// advanceToInProgress walks a fresh request to in_progress, the only state from
// which a result may be recorded.
func advanceToInProgress(t *testing.T, st *Store) Solicitud {
	t.Helper()
	ctx := context.Background()

	paciente := seedPaciente(t, st)
	solicitud := newSolicitud(t, st, paciente.ID)

	if _, err := st.ChangeSolicitudEstado(ctx, solicitud.ID, EstadoEnRevision, "user-laboratorio"); err != nil {
		t.Fatalf("to review: %v", err)
	}
	if _, _, err := st.DecideSolicitud(ctx, solicitud.ID, "user-laboratorio", EstadoAprobada, "", ""); err != nil {
		t.Fatalf("approve: %v", err)
	}
	moved, err := st.ChangeSolicitudEstado(ctx, solicitud.ID, EstadoEnProgreso, "user-laboratorio")
	if err != nil {
		t.Fatalf("to in_progress: %v", err)
	}
	return moved
}

// TestCreateResultadoNotifiesPhysician pins S10: recording a result moves the
// request and creates the notification row the indicator is computed from.
func TestCreateResultadoNotifiesPhysician(t *testing.T) {
	ctx := context.Background()
	st := newTestStore(t)
	solicitud := advanceToInProgress(t, st)

	resultado, updated, err := st.CreateResultado(ctx, solicitud.ID, "user-laboratorio", `{"hemoglobin":13.5}`, "normal")
	if err != nil {
		t.Fatalf("record result: %v", err)
	}
	if resultado.Valores != `{"hemoglobin":13.5}` {
		t.Fatalf("valores = %s", resultado.Valores)
	}
	if updated.Estado != EstadoResultado {
		t.Fatalf("state = %s, want result_recorded", updated.Estado)
	}
	if updated.FechaResultado == nil {
		t.Fatal("result timestamp was not stamped")
	}

	// The requesting physician has exactly one unread notification.
	unread, err := st.CountNotificacionesNoLeidas(ctx, "user-medico", "real")
	if err != nil {
		t.Fatalf("count unread: %v", err)
	}
	if unread != 1 {
		t.Fatalf("unread notifications = %d, want 1", unread)
	}

	list, err := st.ListNotificaciones(ctx, "user-medico", true, "real")
	if err != nil {
		t.Fatalf("list notifications: %v", err)
	}
	if len(list) != 1 || list[0].SolicitudID != solicitud.ID {
		t.Fatalf("notifications = %+v", list)
	}

	// Only the recipient can mark it read.
	if _, err := st.MarkNotificacionLeida(ctx, list[0].ID, "user-direccion"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("foreign mark error = %v, want ErrNotFound", err)
	}
	read, err := st.MarkNotificacionLeida(ctx, list[0].ID, "user-medico")
	if err != nil {
		t.Fatalf("mark read: %v", err)
	}
	if read.LeidaEn == nil {
		t.Fatal("read timestamp was not stamped")
	}
	if unread, err = st.CountNotificacionesNoLeidas(ctx, "user-medico", "real"); err != nil || unread != 0 {
		t.Fatalf("unread after read = %d (err %v), want 0", unread, err)
	}
}

// TestCreateResultadoRequiresInProgress proves a result cannot skip the workflow.
func TestCreateResultadoRequiresInProgress(t *testing.T) {
	ctx := context.Background()
	st := newTestStore(t)
	paciente := seedPaciente(t, st)
	solicitud := newSolicitud(t, st, paciente.ID)

	if _, _, err := st.CreateResultado(ctx, solicitud.ID, "user-laboratorio", "{}", ""); !errors.Is(err, ErrInvalidTransition) {
		t.Fatalf("record from pending error = %v, want ErrInvalidTransition", err)
	}

	solicitud = advanceToInProgress(t, st)
	if _, _, err := st.CreateResultado(ctx, solicitud.ID, "user-laboratorio", "{}", ""); err != nil {
		t.Fatalf("first recording: %v", err)
	}
	if _, _, err := st.CreateResultado(ctx, solicitud.ID, "user-laboratorio", "{}", ""); !errors.Is(err, ErrInvalidTransition) {
		t.Fatalf("second recording error = %v, want ErrInvalidTransition", err)
	}
}

// TestValidateResultadoKeepsFirstValidator proves the validation stamp is
// written once and never overwritten by a later caller.
func TestValidateResultadoKeepsFirstValidator(t *testing.T) {
	ctx := context.Background()
	st := newTestStore(t)
	solicitud := advanceToInProgress(t, st)
	if _, _, err := st.CreateResultado(ctx, solicitud.ID, "user-laboratorio", `{"glucose":92}`, ""); err != nil {
		t.Fatalf("record result: %v", err)
	}

	validated, err := st.ValidateResultado(ctx, solicitud.ID, "user-medico")
	if err != nil {
		t.Fatalf("validate: %v", err)
	}
	if validated.ValidadoEn == nil || validated.ValidadoPor == nil || *validated.ValidadoPor != "user-medico" {
		t.Fatalf("validation stamp = %+v", validated)
	}

	again, err := st.ValidateResultado(ctx, solicitud.ID, "user-direccion")
	if err != nil {
		t.Fatalf("second validation: %v", err)
	}
	if again.ValidadoPor == nil || *again.ValidadoPor != "user-medico" {
		t.Fatalf("validator was overwritten: %+v", again.ValidadoPor)
	}
}
