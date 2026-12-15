package store

import (
	"context"
	"testing"
)

// TestNotificacionesAreScenarioScoped pins the isolation rule on the inbox: the
// generated TO-BE scenario creates its own notifications, and none of them may
// appear in the real inbox or its unread badge.
func TestNotificacionesAreScenarioScoped(t *testing.T) {
	ctx := context.Background()
	st := newTestStore(t)

	// One real notification: record a result on a real request.
	solicitud := advanceToInProgress(t, st)
	if _, _, err := st.CreateResultado(ctx, solicitud.ID, "user-laboratorio", `{"hemoglobin":13.5}`, ""); err != nil {
		t.Fatalf("record real result: %v", err)
	}

	reales, err := st.CountNotificacionesNoLeidas(ctx, "user-medico", "real")
	if err != nil {
		t.Fatalf("count real: %v", err)
	}
	if reales != 1 {
		t.Fatalf("real unread = %d, want 1", reales)
	}

	// Generate the simulated scenario, which notifies the same physician.
	resumen, err := st.SimularEscenario(ctx, simulacionBase())
	if err != nil {
		t.Fatalf("simulate: %v", err)
	}
	if resumen.Notificados == 0 {
		t.Fatal("the scenario created no notifications, so the test proves nothing")
	}

	// The real inbox is unchanged; the simulated inbox carries the scenario's.
	realesTras, err := st.CountNotificacionesNoLeidas(ctx, "user-medico", "real")
	if err != nil {
		t.Fatalf("count real after: %v", err)
	}
	if realesTras != 1 {
		t.Fatalf("real unread after simulation = %d, want 1 (simulated data leaked)", realesTras)
	}

	simuladas, err := st.CountNotificacionesNoLeidas(ctx, "user-medico", "simulated")
	if err != nil {
		t.Fatalf("count simulated: %v", err)
	}
	if simuladas == 0 {
		t.Fatal("simulated unread = 0, want the scenario's notifications")
	}

	// The list is scoped too: the real list holds only the real request.
	listaReal, err := st.ListNotificaciones(ctx, "user-medico", false, "real")
	if err != nil {
		t.Fatalf("list real: %v", err)
	}
	if len(listaReal) != 1 || listaReal[0].SolicitudID != solicitud.ID {
		t.Fatalf("real list = %+v, want only the real request", listaReal)
	}
}
