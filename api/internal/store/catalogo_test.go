package store

import (
	"context"
	"path/filepath"
	"testing"
	"time"
)

// newTestStore opens a migrated and seeded database in a temporary directory.
func newTestStore(t *testing.T) *Store {
	t.Helper()

	st, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { st.Close() })

	if err := st.Migrate(); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if err := st.Seed(); err != nil {
		t.Fatalf("seed: %v", err)
	}
	return st
}

// TestResolveSLAPicksLatestRuleInForce pins S9: the policy in force is the most
// recent rule whose effective date has passed.
func TestResolveSLAPicksLatestRuleInForce(t *testing.T) {
	ctx := context.Background()
	st := newTestStore(t)
	now := time.Now().UTC()

	rule, err := st.ResolveSLA(ctx, "exam-hemograma", PrioridadRutina, now)
	if err != nil {
		t.Fatalf("resolve seeded rule: %v", err)
	}
	if rule.Horas != 24 {
		t.Fatalf("seeded hours = %d, want 24", rule.Horas)
	}

	// A newer policy that took effect yesterday supersedes the seeded one.
	effective := now.Add(-24 * time.Hour).Format(time.RFC3339)
	if _, err := st.CreateSLARegla(ctx, SLARegla{
		TipoExamenID: "exam-hemograma",
		Prioridad:    PrioridadRutina,
		Horas:        12,
		VigenteDesde: effective,
	}, "user-direccion"); err != nil {
		t.Fatalf("create rule: %v", err)
	}

	rule, err = st.ResolveSLA(ctx, "exam-hemograma", PrioridadRutina, now)
	if err != nil {
		t.Fatalf("resolve updated rule: %v", err)
	}
	if rule.Horas != 12 {
		t.Fatalf("hours after update = %d, want 12", rule.Horas)
	}

	// Asking about the past still returns the policy that governed it: history
	// is immutable, which is what keeps old indicators meaningful.
	rule, err = st.ResolveSLA(ctx, "exam-hemograma", PrioridadRutina, now.Add(-72*time.Hour))
	if err != nil {
		t.Fatalf("resolve historical rule: %v", err)
	}
	if rule.Horas != 24 {
		t.Fatalf("historical hours = %d, want 24", rule.Horas)
	}
}

// TestListSLAReglasMarksExactlyOneInForce guards the listing used by the
// configuration screen: one active row per exam and priority, never all of them.
func TestListSLAReglasMarksExactlyOneInForce(t *testing.T) {
	ctx := context.Background()
	st := newTestStore(t)
	now := time.Now().UTC()

	if _, err := st.CreateSLARegla(ctx, SLARegla{
		TipoExamenID: "exam-hemograma",
		Prioridad:    PrioridadRutina,
		Horas:        12,
		VigenteDesde: now.Add(-24 * time.Hour).Format(time.RFC3339),
	}, "user-direccion"); err != nil {
		t.Fatalf("create rule: %v", err)
	}

	rules, err := st.ListSLAReglas(ctx, "exam-hemograma")
	if err != nil {
		t.Fatalf("list rules: %v", err)
	}

	active := map[string]int{}
	for _, r := range rules {
		if r.EsVigente {
			active[r.Prioridad]++
		}
	}
	if active[PrioridadRutina] != 1 {
		t.Fatalf("active routine rules = %d, want exactly 1", active[PrioridadRutina])
	}
	if active[PrioridadUrgente] != 1 {
		t.Fatalf("active urgent rules = %d, want exactly 1", active[PrioridadUrgente])
	}
}

// TestSeedIsIdempotent proves the boot path can run twice without duplicating
// catalog rows.
func TestSeedIsIdempotent(t *testing.T) {
	ctx := context.Background()
	st := newTestStore(t)

	if err := st.Seed(); err != nil {
		t.Fatalf("second seed: %v", err)
	}

	var roles int
	if err := st.DB().GetContext(ctx, &roles, `SELECT COUNT(*) FROM roles`); err != nil {
		t.Fatalf("count roles: %v", err)
	}
	if roles != 4 {
		t.Fatalf("roles = %d, want 4", roles)
	}

	var users int
	if err := st.DB().GetContext(ctx, &users, `SELECT COUNT(*) FROM usuarios`); err != nil {
		t.Fatalf("count users: %v", err)
	}
	if users != 4 {
		t.Fatalf("users = %d, want 4", users)
	}
}

// TestHistoricalTimelineReconstructsMilestones pins the AS-IS migration trail.
// HIST-20260401-002 must show creation, approval, result, validation and migration,
// not only the final migrated snapshot.
func TestHistoricalTimelineReconstructsMilestones(t *testing.T) {
	ctx := context.Background()
	st := newTestStore(t)

	timeline, err := st.Timeline(ctx, "solicitud", "hist-sol-002")
	if err != nil {
		t.Fatalf("load historical timeline: %v", err)
	}

	seen := map[string]bool{}
	for _, event := range timeline {
		seen[event.Accion] = true
	}
	for _, action := range []string{"created", "state_changed", "decision", "result_recorded", "result_validated", "migrated"} {
		if !seen[action] {
			t.Errorf("HIST-20260401-002 timeline missing %q: %+v", action, timeline)
		}
	}

	// Running seed again must repair rather than duplicate or leave the timeline stale.
	if err := st.Seed(); err != nil {
		t.Fatalf("reseed store: %v", err)
	}
	timelineAgain, err := st.Timeline(ctx, "solicitud", "hist-sol-002")
	if err != nil {
		t.Fatalf("reload historical timeline: %v", err)
	}
	if len(timelineAgain) != len(timeline) {
		t.Fatalf("timeline length after repair = %d, want %d", len(timelineAgain), len(timeline))
	}
}
