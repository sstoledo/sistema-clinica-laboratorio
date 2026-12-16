package httpapi

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"

	"clinica/api/internal/store"
)

type resultadoRequest struct {
	Valores     json.RawMessage `json:"valores"`
	Observacion string          `json:"observacion"`
}

// handleGetResultado returns the result recorded for a request.
func (a *API) handleGetResultado(w http.ResponseWriter, r *http.Request) {
	resultado, err := a.Store.GetResultado(r.Context(), r.PathValue("id"))
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "No se ha registrado un resultado para esta solicitud")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "get_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, resultado)
}

// handleCreateResultado records the result, moves the request to result_recorded
// and notifies the requesting physician in one transaction.
func (a *API) handleCreateResultado(w http.ResponseWriter, r *http.Request) {
	var req resultadoRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_body", err.Error())
		return
	}

	valores := "{}"
	if len(req.Valores) > 0 {
		trimmed := bytes.TrimSpace(req.Valores)
		if len(trimmed) == 0 || trimmed[0] != '{' || !json.Valid(trimmed) {
			writeError(w, http.StatusBadRequest, "invalid_body", "Los valores deben ser un objeto JSON")
			return
		}
		valores = string(trimmed)
	}

	resultado, solicitud, err := a.Store.CreateResultado(
		r.Context(), r.PathValue("id"), actorID(r), valores, req.Observacion)
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", "La solicitud no existe")
		return
	case errors.Is(err, store.ErrInvalidTransition):
		writeError(w, http.StatusConflict, "invalid_transition", "Solo se puede registrar un resultado cuando la solicitud está en ejecución")
		return
	case err != nil:
		writeError(w, http.StatusInternalServerError, "create_failed", err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{
		"resultado": resultado,
		"solicitud": solicitud,
	})
}

// handleValidateResultado stamps the physician validation on a recorded result.
func (a *API) handleValidateResultado(w http.ResponseWriter, r *http.Request) {
	resultado, err := a.Store.ValidateResultado(r.Context(), r.PathValue("id"), actorID(r))
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "No se ha registrado un resultado para esta solicitud")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "validate_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, resultado)
}
