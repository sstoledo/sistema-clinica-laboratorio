package httpapi

import (
	"context"
	"net/http"
	"strings"

	"clinica/api/internal/auth"
)

type contextKey string

const sessionCtxKey contextKey = "session"

// withSession loads the session carried by the cookie, if any. It never
// rejects a request: public routes simply run without a session, and
// requireAuth decides what is protected.
func withSession(svc *auth.Service, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(auth.CookieName)
		if err != nil || strings.TrimSpace(cookie.Value) == "" {
			next.ServeHTTP(w, r)
			return
		}

		session, err := svc.Authenticate(r.Context(), cookie.Value)
		if err != nil {
			// A stale or forged cookie is not an error worth logging; the user
			// is simply anonymous.
			next.ServeHTTP(w, r)
			return
		}

		ctx := context.WithValue(r.Context(), sessionCtxKey, session)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func sessionFrom(ctx context.Context) (auth.Session, bool) {
	s, ok := ctx.Value(sessionCtxKey).(auth.Session)
	return s, ok
}

// requireAuth rejects anonymous requests and, when permiso is not empty,
// requests whose role lacks that permission. Authorization is enforced here,
// on the server, never in the UI.
func requireAuth(permiso string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		session, ok := sessionFrom(r.Context())
		if !ok {
			writeError(w, http.StatusUnauthorized, "unauthorized", "authentication required")
			return
		}
		if permiso != "" && !session.Can(permiso) {
			writeError(w, http.StatusForbidden, "forbidden", "missing permission: "+permiso)
			return
		}
		next(w, r)
	}
}
