package httpapi

import (
	"errors"
	"net/http"
	"strconv"

	"clinica/api/internal/store"
)

type solicitudRequest struct {
	PacienteID    string `json:"paciente_id"`
	TipoExamenID  string `json:"tipo_examen_id"`
	Prioridad     string `json:"prioridad"`
	Observaciones string `json:"observaciones"`
	RepeticionDe  string `json:"repeticion_de"`
}

type solicitudEstadoRequest struct {
	Estado string `json:"estado"`
}

type aprobacionRequest struct {
	Decision     string `json:"decision"`
	MotivoCodigo string `json:"motivo_codigo"`
	Comentario   string `json:"comentario"`
}

// handleListSolicitudes returns requests filtered by state, priority, owner,
// patient, exam type or scenario.
func (a *API) handleListSolicitudes(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, _ := strconv.Atoi(q.Get("limit"))

	solicitudes, err := a.Store.ListSolicitudes(r.Context(), store.SolicitudFilter{
		Estado:       q.Get("estado"),
		Prioridad:    q.Get("prioridad"),
		MedicoID:     q.Get("medico_id"),
		PacienteID:   q.Get("paciente_id"),
		TipoExamenID: q.Get("tipo_examen_id"),
		Escenario:    q.Get("escenario"),
		Limit:        limit,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "list_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"solicitudes": solicitudes})
}

// handleGetSolicitud returns one request together with its audit trail and its
// approval decisions. The timeline is what replaces the "no traceability"
// problem of the manual process.
func (a *API) handleGetSolicitud(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	solicitud, err := a.Store.GetSolicitud(r.Context(), id)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "request does not exist")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "get_failed", err.Error())
		return
	}

	timeline, err := a.Store.Timeline(r.Context(), "solicitud", id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "timeline_failed", err.Error())
		return
	}
	aprobaciones, err := a.Store.ListAprobaciones(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "approvals_failed", err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"solicitud":    solicitud,
		"timeline":     timeline,
		"aprobaciones": aprobaciones,
	})
}

// handleCreateSolicitud registers a request for the authenticated physician and
// freezes the SLA policy in force.
func (a *API) handleCreateSolicitud(w http.ResponseWriter, r *http.Request) {
	var req solicitudRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_body", err.Error())
		return
	}
	if req.PacienteID == "" || req.TipoExamenID == "" || req.Prioridad == "" {
		writeError(w, http.StatusBadRequest, "invalid_body", "paciente_id, tipo_examen_id and prioridad are required")
		return
	}
	if !store.ValidPrioridad(req.Prioridad) {
		writeError(w, http.StatusBadRequest, "invalid_priority", "prioridad must be urgent or routine")
		return
	}

	in := store.Solicitud{
		PacienteID:    req.PacienteID,
		MedicoID:      actorID(r),
		TipoExamenID:  req.TipoExamenID,
		Prioridad:     req.Prioridad,
		Observaciones: req.Observaciones,
	}
	if req.RepeticionDe != "" {
		in.RepeticionDe = &req.RepeticionDe
	}

	created, err := a.Store.CreateSolicitud(r.Context(), in, actorID(r))
	switch {
	case errors.Is(err, store.ErrNoSLA):
		writeError(w, http.StatusConflict, "no_sla_rule", "no SLA policy is in force for that exam type and priority")
		return
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusBadRequest, "invalid_reference", "paciente_id or tipo_examen_id does not exist")
		return
	case err != nil:
		writeError(w, http.StatusInternalServerError, "create_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

// handleChangeSolicitudEstado performs a legal transition of the state machine.
func (a *API) handleChangeSolicitudEstado(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	var req solicitudEstadoRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_body", err.Error())
		return
	}
	if !store.ValidSolicitudEstado(req.Estado) {
		writeError(w, http.StatusBadRequest, "invalid_state", "unknown request state: "+req.Estado)
		return
	}

	updated, err := a.Store.ChangeSolicitudEstado(r.Context(), id, req.Estado, actorID(r))
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", "request does not exist")
		return
	case errors.Is(err, store.ErrInvalidTransition):
		writeError(w, http.StatusConflict, "invalid_transition", "that state change is not allowed from the current state")
		return
	case err != nil:
		writeError(w, http.StatusInternalServerError, "update_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

// handleDecideSolicitud records an approval decision: approve, observe or reject.
func (a *API) handleDecideSolicitud(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	var req aprobacionRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_body", err.Error())
		return
	}
	if !store.ValidDecision(req.Decision) {
		writeError(w, http.StatusBadRequest, "invalid_decision", "decision must be approved, observed or rejected")
		return
	}

	solicitud, aprobacion, err := a.Store.DecideSolicitud(
		r.Context(), id, actorID(r), req.Decision, req.MotivoCodigo, req.Comentario)
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", "request does not exist")
		return
	case errors.Is(err, store.ErrInvalidTransition):
		writeError(w, http.StatusConflict, "invalid_transition", "that decision is not allowed from the current state")
		return
	case err != nil:
		writeError(w, http.StatusBadRequest, "decision_failed", err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{
		"solicitud":  solicitud,
		"aprobacion": aprobacion,
	})
}
