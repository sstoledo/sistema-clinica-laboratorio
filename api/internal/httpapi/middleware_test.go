package httpapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"clinica/api/internal/auth"
	"clinica/api/internal/store"
)

func TestRequireAuthRejectsAnonymous(t *testing.T) {
	called := false
	h := requireAuth("", func(w http.ResponseWriter, r *http.Request) {
		called = true
	})

	rec := httptest.NewRecorder()
	h(rec, httptest.NewRequest(http.MethodGet, "/api/auth/me", nil))

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
	if called {
		t.Fatal("handler ran for an anonymous request")
	}
}

func TestRequireAuthRejectsMissingPermission(t *testing.T) {
	session := auth.Session{
		Usuario:  store.Usuario{ID: "u1", RolNombre: "medico"},
		Permisos: []string{"solicitudes:ver"},
	}
	h := requireAuth("aprobaciones:crear", func(w http.ResponseWriter, r *http.Request) {})

	req := httptest.NewRequest(http.MethodPost, "/api/aprobaciones", nil)
	req = req.WithContext(context.WithValue(req.Context(), sessionCtxKey, session))

	rec := httptest.NewRecorder()
	h(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusForbidden)
	}
}

func TestRequireAuthAllowsGrantedPermission(t *testing.T) {
	session := auth.Session{
		Usuario:  store.Usuario{ID: "u2", RolNombre: "laboratorio"},
		Permisos: []string{"aprobaciones:crear", "resultados:registrar"},
	}
	called := false
	h := requireAuth("aprobaciones:crear", func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.WriteHeader(http.StatusNoContent)
	})

	req := httptest.NewRequest(http.MethodPost, "/api/aprobaciones", nil)
	req = req.WithContext(context.WithValue(req.Context(), sessionCtxKey, session))

	rec := httptest.NewRecorder()
	h(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNoContent)
	}
	if !called {
		t.Fatal("handler did not run for an authorized request")
	}
}

func TestRequireAuthAcceptsAnySessionForEmptyPermission(t *testing.T) {
	session := auth.Session{Usuario: store.Usuario{ID: "u3", RolNombre: "recepcion"}}
	h := requireAuth("", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/api/x", nil)
	req = req.WithContext(context.WithValue(req.Context(), sessionCtxKey, session))

	rec := httptest.NewRecorder()
	h(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
}
