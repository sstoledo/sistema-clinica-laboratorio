package httpapi

import (
	"net/http"

	"clinica/api/internal/store"
)

type slaRequest struct {
	TipoExamenID string `json:"tipo_examen_id"`
	Prioridad    string `json:"prioridad"`
	Horas        int    `json:"horas"`
	VigenteDesde string `json:"vigente_desde"`
}

// handleListTiposExamen returns the exam catalogue.
func (a *API) handleListTiposExamen(w http.ResponseWriter, r *http.Request) {
	tipos, err := a.Store.ListTiposExamen(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "list_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"tipos_examen": tipos})
}

// handleListSLAReglas returns the SLA policy history, marking the row in force.
func (a *API) handleListSLAReglas(w http.ResponseWriter, r *http.Request) {
	reglas, err := a.Store.ListSLAReglas(r.Context(), r.URL.Query().Get("tipo_examen_id"))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "list_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"sla_reglas": reglas})
}

// handleCreateSLARegla appends a new policy version. It never edits history:
// past requests keep the value they froze at creation time.
func (a *API) handleCreateSLARegla(w http.ResponseWriter, r *http.Request) {
	var req slaRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_body", err.Error())
		return
	}
	if req.TipoExamenID == "" {
		writeError(w, http.StatusBadRequest, "invalid_body", "El tipo de examen es obligatorio")
		return
	}
	if !store.ValidPrioridad(req.Prioridad) {
		writeError(w, http.StatusBadRequest, "invalid_priority", "La prioridad debe ser urgente o rutina")
		return
	}
	if req.Horas <= 0 {
		writeError(w, http.StatusBadRequest, "invalid_body", "Las horas deben ser mayores que cero")
		return
	}

	ok, err := a.Store.TipoExamenExists(r.Context(), req.TipoExamenID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "lookup_failed", err.Error())
		return
	}
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid_exam_type", "El tipo de examen no corresponde a un examen válido")
		return
	}

	vigente, err := parseFecha(req.VigenteDesde)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_date", err.Error())
		return
	}

	regla, err := a.Store.CreateSLARegla(r.Context(), store.SLARegla{
		TipoExamenID: req.TipoExamenID,
		Prioridad:    req.Prioridad,
		Horas:        req.Horas,
		VigenteDesde: vigente,
	}, actorID(r))
	if isUniqueViolation(err) {
		writeError(w, http.StatusConflict, "duplicate_rule", "Ya existe una regla para ese examen, prioridad y fecha de vigencia")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "create_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, regla)
}
