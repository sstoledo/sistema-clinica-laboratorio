package httpapi

import (
	"net/http"

	"clinica/api/internal/store"
)

type pacienteRequest struct {
	Documento       string `json:"documento"`
	Nombre          string `json:"nombre"`
	FechaNacimiento string `json:"fecha_nacimiento"`
	Telefono        string `json:"telefono"`
}

// handleListPacientes searches patients by document or name.
func (a *API) handleListPacientes(w http.ResponseWriter, r *http.Request) {
	pacientes, err := a.Store.ListPacientes(r.Context(), r.URL.Query().Get("q"))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "list_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"pacientes": pacientes})
}

// handleCreatePaciente registers a patient.
func (a *API) handleCreatePaciente(w http.ResponseWriter, r *http.Request) {
	var req pacienteRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_body", err.Error())
		return
	}
	if req.Documento == "" || req.Nombre == "" {
		writeError(w, http.StatusBadRequest, "invalid_body", "El documento y el nombre son obligatorios")
		return
	}

	nacimiento, err := parseFecha(req.FechaNacimiento)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_date", err.Error())
		return
	}

	paciente := store.Paciente{
		Documento: req.Documento,
		Nombre:    req.Nombre,
		Telefono:  req.Telefono,
	}
	if nacimiento != "" {
		paciente.FechaNacimiento = &nacimiento
	}

	created, err := a.Store.CreatePaciente(r.Context(), paciente)
	if isUniqueViolation(err) {
		writeError(w, http.StatusConflict, "duplicate_document", "Ya existe un paciente con ese documento")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "create_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, created)
}
