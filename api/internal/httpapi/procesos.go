package httpapi

import (
	"errors"
	"net/http"

	"clinica/api/internal/store"
)

type procesoRequest struct {
	Codigo        string `json:"codigo"`
	Nombre        string `json:"nombre"`
	Descripcion   string `json:"descripcion"`
	Clasificacion string `json:"clasificacion"`
	Objetivo      string `json:"objetivo"`
}

type etapaRequest struct {
	Orden            int    `json:"orden"`
	Nombre           string `json:"nombre"`
	Descripcion      string `json:"descripcion"`
	RolResponsableID string `json:"rol_responsable_id"`
	SLAHoras         *int   `json:"sla_horas"`
}

// handleListProcesos returns every documented process with its stage count.
func (a *API) handleListProcesos(w http.ResponseWriter, r *http.Request) {
	procesos, err := a.Store.ListProcesos(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "list_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"procesos": procesos})
}

// handleGetProceso returns one process with its ordered stages.
func (a *API) handleGetProceso(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	proceso, etapas, err := a.Store.GetProceso(r.Context(), id)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "process does not exist")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "get_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"proceso": proceso, "etapas": etapas})
}

// handleCreateProceso registers a new documented process.
func (a *API) handleCreateProceso(w http.ResponseWriter, r *http.Request) {
	var req procesoRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_body", err.Error())
		return
	}
	if req.Codigo == "" || req.Nombre == "" {
		writeError(w, http.StatusBadRequest, "invalid_body", "codigo and nombre are required")
		return
	}
	if req.Clasificacion == "" {
		req.Clasificacion = "clinical"
	}

	proceso, err := a.Store.CreateProceso(r.Context(), store.Proceso{
		Codigo:        req.Codigo,
		Nombre:        req.Nombre,
		Descripcion:   req.Descripcion,
		Clasificacion: req.Clasificacion,
		Objetivo:      req.Objetivo,
	}, actorID(r))
	if isUniqueViolation(err) {
		writeError(w, http.StatusConflict, "duplicate_code", "a process with that codigo already exists")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "create_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, proceso)
}

// handleCreateEtapa appends an ordered stage to a process.
func (a *API) handleCreateEtapa(w http.ResponseWriter, r *http.Request) {
	procesoID := r.PathValue("id")

	var req etapaRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_body", err.Error())
		return
	}
	if req.Nombre == "" {
		writeError(w, http.StatusBadRequest, "invalid_body", "nombre is required")
		return
	}
	if req.Orden <= 0 {
		writeError(w, http.StatusBadRequest, "invalid_body", "orden must be greater than zero")
		return
	}
	if req.SLAHoras != nil && *req.SLAHoras <= 0 {
		writeError(w, http.StatusBadRequest, "invalid_body", "sla_horas must be greater than zero when provided")
		return
	}

	etapa := store.Etapa{
		ProcesoID:   procesoID,
		Orden:       req.Orden,
		Nombre:      req.Nombre,
		Descripcion: req.Descripcion,
		SLAHoras:    req.SLAHoras,
	}
	if req.RolResponsableID != "" {
		etapa.RolResponsableID = &req.RolResponsableID
	}

	created, err := a.Store.CreateEtapa(r.Context(), etapa, actorID(r))
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "process does not exist")
		return
	}
	if isUniqueViolation(err) {
		writeError(w, http.StatusConflict, "duplicate_order", "that orden already exists in this process")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "create_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, created)
}
