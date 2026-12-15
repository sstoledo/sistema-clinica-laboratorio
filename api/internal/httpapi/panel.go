package httpapi

import (
	"net/http"
	"time"
)

// handlePanel returns the control panel: indicators of the period plus the live
// backlog. It is one request on purpose — the dashboard opens on a single round
// trip, and every screen shows numbers computed from the same instant.
func (a *API) handlePanel(w http.ResponseWriter, r *http.Request) {
	// The panel is an operational view: it defaults to the current month rather
	// than the whole history, which is what a report shows.
	inicioDeMes := time.Now().UTC()
	inicioDeMes = time.Date(inicioDeMes.Year(), inicioDeMes.Month(), 1, 0, 0, 0, 0, time.UTC)

	periodo, err := parsePeriodoDesde(r, inicioDeMes.Format("2006-01-02"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_period", err.Error())
		return
	}

	panel, err := a.Store.Panel(r.Context(), periodo, actorID(r))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "panel_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, panel)
}
