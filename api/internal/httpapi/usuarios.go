package httpapi

import (
	"net/http"
)

// handleListUsuarios returns the active roster. Any authenticated user can read
// it: the activity form has to name a responsable, and a user id is not a useful
// label. The projection carries no password hash.
func (a *API) handleListUsuarios(w http.ResponseWriter, r *http.Request) {
	usuarios, err := a.Store.ListUsuarios(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "list_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"usuarios": usuarios})
}
