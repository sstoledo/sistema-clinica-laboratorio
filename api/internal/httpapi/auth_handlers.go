package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"clinica/api/internal/auth"
)

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type userResponse struct {
	ID       string   `json:"id"`
	Nombre   string   `json:"nombre"`
	Email    string   `json:"email"`
	Rol      string   `json:"rol"`
	Permisos []string `json:"permisos"`
}

func toUserResponse(s auth.Session) userResponse {
	return userResponse{
		ID:       s.Usuario.ID,
		Nombre:   s.Usuario.Nombre,
		Email:    s.Usuario.Email,
		Rol:      s.Usuario.RolNombre,
		Permisos: s.Permisos,
	}
}

// handleLogin verifies credentials, creates a server-side session and sets the
// session cookie.
func (a *API) handleLogin(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	var req loginRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_body", "Se esperaba un cuerpo JSON con correo y contraseña")
		return
	}
	if req.Email == "" || req.Password == "" {
		writeError(w, http.StatusBadRequest, "invalid_body", "El correo y la contraseña son obligatorios")
		return
	}

	token, session, err := a.Auth.Login(r.Context(), req.Email, req.Password)
	switch {
	case errors.Is(err, auth.ErrInvalidCredentials):
		// Same message for unknown user and wrong password.
		writeError(w, http.StatusUnauthorized, "invalid_credentials", "El correo o la contraseña son incorrectos")
		return
	case errors.Is(err, auth.ErrInactive):
		writeError(w, http.StatusForbidden, "inactive_account", "Esta cuenta está deshabilitada")
		return
	case err != nil:
		writeError(w, http.StatusInternalServerError, "login_failed", err.Error())
		return
	}

	a.setSessionCookie(w, token, session.ExpiraEn)
	writeJSON(w, http.StatusOK, toUserResponse(session))
}

// handleLogout destroys the session and clears the cookie.
func (a *API) handleLogout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(auth.CookieName); err == nil {
		if err := a.Auth.Logout(r.Context(), cookie.Value); err != nil {
			writeError(w, http.StatusInternalServerError, "logout_failed", err.Error())
			return
		}
	}
	a.clearSessionCookie(w)
	w.WriteHeader(http.StatusNoContent)
}

// handleMe returns the authenticated user and its permissions, so the frontend
// can render the right navigation without guessing.
func (a *API) handleMe(w http.ResponseWriter, r *http.Request) {
	session, ok := sessionFrom(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "Se requiere autenticación")
		return
	}
	writeJSON(w, http.StatusOK, toUserResponse(session))
}

func (a *API) setSessionCookie(w http.ResponseWriter, token string, expira time.Time) {
	http.SetCookie(w, &http.Cookie{
		Name:     auth.CookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   a.CookieSecure,
		SameSite: http.SameSiteLaxMode,
		Expires:  expira,
		MaxAge:   int(time.Until(expira).Seconds()),
	})
}

func (a *API) clearSessionCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     auth.CookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   a.CookieSecure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})
}
