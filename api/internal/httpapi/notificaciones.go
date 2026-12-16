package httpapi

import (
	"errors"
	"net/http"

	"clinica/api/internal/store"
)

// handleListNotificaciones returns the session user's inbox. The recipient comes
// from the session, never from a query parameter: nobody reads someone else's
// notifications.
func (a *API) handleListNotificaciones(w http.ResponseWriter, r *http.Request) {
	userID := actorID(r)
	unreadOnly := r.URL.Query().Get("solo_no_leidas") == "true"
	escenario := r.URL.Query().Get("escenario")
	if escenario == "" {
		escenario = "real"
	}
	if escenario != "real" && escenario != "simulated" {
		writeError(w, http.StatusBadRequest, "invalid_scenario", "El escenario debe ser real o simulado")
		return
	}

	notificaciones, err := a.Store.ListNotificaciones(r.Context(), userID, unreadOnly, escenario)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "list_failed", err.Error())
		return
	}
	unread, err := a.Store.CountNotificacionesNoLeidas(r.Context(), userID, escenario)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "count_failed", err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"notificaciones": notificaciones,
		"no_leidas":      unread,
	})
}

// handleMarkNotificacionLeida marks one of the session user's notifications read.
func (a *API) handleMarkNotificacionLeida(w http.ResponseWriter, r *http.Request) {
	notificacion, err := a.Store.MarkNotificacionLeida(r.Context(), r.PathValue("id"), actorID(r))
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "La notificación no existe para este usuario")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "update_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, notificacion)
}
