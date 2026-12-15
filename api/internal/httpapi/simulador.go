package httpapi

import (
	"errors"
	"io"
	"net/http"
	"time"

	"clinica/api/internal/store"
)

// simulacionRequest carries the scenario parameters. Every field is optional:
// the panel offers one button and the defence needs a repeatable default.
type simulacionRequest struct {
	Semilla *int64 `json:"semilla"`
	N       *int   `json:"n"`
	Dias    *int   `json:"dias"`
	Desde   string `json:"desde"`
}

// handleSimularEscenario regenerates the labelled TO-BE scenario and answers with
// its report, so one call produces the whole before/after comparison.
func (a *API) handleSimularEscenario(w http.ResponseWriter, r *http.Request) {
	var req simulacionRequest
	// An empty body is valid: it asks for the default scenario.
	if err := decodeJSON(w, r, &req); err != nil && !errors.Is(err, io.EOF) {
		writeError(w, http.StatusBadRequest, "invalid_body", err.Error())
		return
	}

	params := store.ParametrosSimulacion{Semilla: 42, N: 200, Dias: 30}
	if req.Semilla != nil {
		params.Semilla = *req.Semilla
	}
	if req.N != nil {
		params.N = *req.N
	}
	if req.Dias != nil {
		params.Dias = *req.Dias
	}

	// The default period is the current month: a complete, closed window.
	mes := time.Now().UTC()
	params.Desde = time.Date(mes.Year(), mes.Month(), 1, 0, 0, 0, 0, time.UTC)
	if req.Desde != "" {
		desde, _, err := parseDayOrInstant(req.Desde)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid_body", err.Error())
			return
		}
		params.Desde = desde
	}

	resumen, err := a.Store.SimularEscenario(r.Context(), params)
	if errors.Is(err, store.ErrParametrosSimulacion) {
		writeError(w, http.StatusBadRequest, "invalid_body", err.Error())
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "simulation_failed", err.Error())
		return
	}

	// The report is computed for the generated window, so the caller sees the
	// simulated period measured by the same engine that measures reality.
	desde, err := time.Parse(time.RFC3339, resumen.Desde)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "simulation_failed", err.Error())
		return
	}
	hasta, err := time.Parse(time.RFC3339, resumen.Hasta)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "simulation_failed", err.Error())
		return
	}
	reporte, err := a.Store.ReporteDesempeno(r.Context(), store.Periodo{
		Desde: desde, Hasta: hasta, Escenario: "simulated",
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "report_failed", err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{
		"resumen": resumen,
		"reporte": reporte,
	})
}
