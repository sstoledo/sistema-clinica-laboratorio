package store

import (
	"context"
	"strings"
	"testing"
)

// TestNotificacionesAreScenarioScoped pins the isolation rule on the inbox: the
// generated TO-BE scenario creates its own notifications, and none of them may
// appear in the real inbox or its unread badge.
func TestNotificacionesAreScenarioScoped(t *testing.T) {
	ctx := context.Background()
	st := newTestStore(t)

	// One real notification: record a result on a real request. The historical
	// migration also left read notifications in the real scenario, so the
	// assertion is about the new notification and the absence of simulated ones.
	solicitud := advanceToInProgress(t, st)
	if _, _, err := st.CreateResultado(ctx, solicitud.ID, "user-laboratorio", `{"hemoglobin":13.5}`, ""); err != nil {
		t.Fatalf("record real result: %v", err)
	}

	reales, err := st.CountNotificacionesNoLeidas(ctx, "user-medico", "real")
	if err != nil {
		t.Fatalf("count real: %v", err)
	}
	if reales < 1 {
		t.Fatalf("real unread = %d, want at least the new notification", reales)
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
	if realesTras != reales {
		t.Fatalf("real unread after simulation = %d, want %d (simulated data leaked)", realesTras, reales)
	}

	simuladas, err := st.CountNotificacionesNoLeidas(ctx, "user-medico", "simulated")
	if err != nil {
		t.Fatalf("count simulated: %v", err)
	}
	if simuladas == 0 {
		t.Fatal("simulated unread = 0, want the scenario's notifications")
	}

	// The list is scoped too: it holds the new real request and no generated
	// request, even though the migrated history is also in the real scenario.
	listaReal, err := st.ListNotificaciones(ctx, "user-medico", false, "real")
	if err != nil {
		t.Fatalf("list real: %v", err)
	}
	encontrada := false
	for _, n := range listaReal {
		if n.SolicitudID == solicitud.ID {
			encontrada = true
		}
		if strings.HasPrefix(n.SolicitudCodigo, "SIM-") {
			t.Fatalf("simulated notification leaked into real inbox: %+v", n)
		}
	}
	if !encontrada {
		t.Fatalf("new real notification missing from inbox: %+v", listaReal)
	}
}
