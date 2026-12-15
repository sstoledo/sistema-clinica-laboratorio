package store

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

// TestListUsuariosReturnsRosterWithoutSecrets pins the roster projection: the
// frontend needs names and roles to assign a responsable, and must never receive
// a password hash.
func TestListUsuariosReturnsRosterWithoutSecrets(t *testing.T) {
	ctx := context.Background()
	st := newTestStore(t)

	usuarios, err := st.ListUsuarios(ctx)
	if err != nil {
		t.Fatalf("list users: %v", err)
	}
	if len(usuarios) != 4 {
		t.Fatalf("users = %d, want the 4 seeded demo accounts", len(usuarios))
	}

	roles := map[string]bool{}
	for _, u := range usuarios {
		if u.ID == "" || u.Nombre == "" || u.Email == "" || u.Rol == "" {
			t.Fatalf("incomplete row: %+v", u)
		}
		roles[u.Rol] = true
	}
	for _, r := range []string{"direccion", "medico", "laboratorio", "recepcion"} {
		if !roles[r] {
			t.Fatalf("role %q missing from the roster", r)
		}
	}

	// The type has no hash field, so a marshal is the proof the transport cannot
	// carry one either.
	raw, err := json.Marshal(usuarios)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if strings.Contains(strings.ToLower(string(raw)), "password") || strings.Contains(string(raw), "$argon2") {
		t.Fatalf("roster leaks a secret: %s", raw)
	}
}
