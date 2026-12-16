package httpapi

import (
	"errors"
	"net/http"
	"strconv"

	"clinica/api/internal/store"
)

type actividadRequest struct {
	Titulo        string `json:"titulo"`
	Descripcion   string `json:"descripcion"`
	ResponsableID string `json:"responsable_id"`
	ProcesoID     string `json:"proceso_id"`
	EtapaID       string `json:"etapa_id"`
	SolicitudID   string `json:"solicitud_id"`
	Estado        string `json:"estado"`
	FechaLimite   string `json:"fecha_limite"`
}

type actividadEstadoRequest struct {
	Estado string `json:"estado"`
}

// handleListActividades returns activities filtered by owner, state or request.
func (a *API) handleListActividades(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, _ := strconv.Atoi(q.Get("limit"))

	actividades, err := a.Store.ListActividades(r.Context(), store.ActividadFilter{
		ResponsableID: q.Get("responsable_id"),
		Estado:        q.Get("estado"),
		SolicitudID:   q.Get("solicitud_id"),
		Limit:         limit,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "list_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"actividades": actividades})
}

// handleCreateActividad creates an activity with an owner and a due date.
func (a *API) handleCreateActividad(w http.ResponseWriter, r *http.Request) {
	var req actividadRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_body", err.Error())
		return
	}
	if req.Titulo == "" || req.ResponsableID == "" {
		writeError(w, http.StatusBadRequest, "invalid_body", "El título y el responsable son obligatorios")
		return
	}
	if req.Estado != "" && !store.ValidActividadEstado(req.Estado) {
		writeError(w, http.StatusBadRequest, "invalid_state", "Estado de actividad desconocido: "+req.Estado)
		return
	}
	if _, err := a.Store.UserByID(r.Context(), req.ResponsableID); errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusBadRequest, "invalid_responsable", "El responsable no corresponde a un usuario válido")
		return
	}

	limite, err := parseFecha(req.FechaLimite)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_date", err.Error())
		return
	}

	act := store.Actividad{
		Titulo:        req.Titulo,
		Descripcion:   req.Descripcion,
		ResponsableID: req.ResponsableID,
		Estado:        req.Estado,
	}
	if limite != "" {
		act.FechaLimite = &limite
	}
	if req.ProcesoID != "" {
		act.ProcesoID = &req.ProcesoID
	}
	if req.EtapaID != "" {
		act.EtapaID = &req.EtapaID
	}
	if req.SolicitudID != "" {
		act.SolicitudID = &req.SolicitudID
	}

	created, err := a.Store.CreateActividad(r.Context(), act, actorID(r))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "create_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

// handleUpdateActividadEstado moves an activity through its lifecycle.
func (a *API) handleUpdateActividadEstado(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	var req actividadEstadoRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_body", err.Error())
		return
	}
	if !store.ValidActividadEstado(req.Estado) {
		writeError(w, http.StatusBadRequest, "invalid_state", "Estado de actividad desconocido: "+req.Estado)
		return
	}

	updated, err := a.Store.UpdateActividadEstado(r.Context(), id, req.Estado, actorID(r))
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "La actividad no existe")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "update_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, updated)
}
