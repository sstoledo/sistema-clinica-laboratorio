// Package httpapi wires the HTTP surface: routing, middleware and handlers.
package httpapi

import (
	"net/http"

	"clinica/api/internal/auth"
	"clinica/api/internal/store"
)

// API carries the dependencies every handler needs.
type API struct {
	Store        *store.Store
	Auth         *auth.Service
	CORSOrigin   string
	CookieSecure bool
}

// NewRouter builds the API mux with the shared middleware chain applied.
func NewRouter(a *API) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/health", handleHealth)
	mux.HandleFunc("GET /api/ready", a.handleReady)

	mux.HandleFunc("POST /api/auth/login", a.handleLogin)
	mux.HandleFunc("POST /api/auth/logout", a.handleLogout)
	mux.HandleFunc("GET /api/auth/me", requireAuth("", a.handleMe))

	// Process documentation: reading is open to any authenticated user,
	// changing it requires the management permission.
	mux.HandleFunc("GET /api/procesos", requireAuth("", a.handleListProcesos))
	mux.HandleFunc("GET /api/procesos/{id}", requireAuth("", a.handleGetProceso))
	mux.HandleFunc("POST /api/procesos", requireAuth("procesos:gestionar", a.handleCreateProceso))
	mux.HandleFunc("POST /api/procesos/{id}/etapas", requireAuth("procesos:gestionar", a.handleCreateEtapa))

	mux.HandleFunc("GET /api/actividades", requireAuth("actividades:ver", a.handleListActividades))
	mux.HandleFunc("POST /api/actividades", requireAuth("actividades:gestionar", a.handleCreateActividad))
	mux.HandleFunc("PATCH /api/actividades/{id}", requireAuth("actividades:gestionar", a.handleUpdateActividadEstado))

	mux.HandleFunc("GET /api/tipos-examen", requireAuth("", a.handleListTiposExamen))
	mux.HandleFunc("GET /api/sla", requireAuth("", a.handleListSLAReglas))
	mux.HandleFunc("POST /api/sla", requireAuth("config:gestionar", a.handleCreateSLARegla))

	// Patients: any authenticated user can look them up (a physician needs the
	// list to create a request); registering one belongs to reception.
	mux.HandleFunc("GET /api/pacientes", requireAuth("", a.handleListPacientes))
	mux.HandleFunc("POST /api/pacientes", requireAuth("pacientes:gestionar", a.handleCreatePaciente))

	// The roster is readable by any authenticated user: the activity form has to
	// assign a responsable, and the response never carries a password hash.
	mux.HandleFunc("GET /api/usuarios", requireAuth("", a.handleListUsuarios))

	// Requests and the approval decisions that move them. The laboratory role
	// owns the workflow steps, so both use aprobaciones:crear.
	mux.HandleFunc("GET /api/solicitudes", requireAuth("solicitudes:ver", a.handleListSolicitudes))
	mux.HandleFunc("GET /api/solicitudes/{id}", requireAuth("solicitudes:ver", a.handleGetSolicitud))
	mux.HandleFunc("POST /api/solicitudes", requireAuth("solicitudes:crear", a.handleCreateSolicitud))
	mux.HandleFunc("PATCH /api/solicitudes/{id}/estado", requireAuth("aprobaciones:crear", a.handleChangeSolicitudEstado))
	mux.HandleFunc("POST /api/solicitudes/{id}/aprobaciones", requireAuth("aprobaciones:crear", a.handleDecideSolicitud))

	// Results: the laboratory records, the physician validates.
	mux.HandleFunc("GET /api/solicitudes/{id}/resultado", requireAuth("solicitudes:ver", a.handleGetResultado))
	mux.HandleFunc("POST /api/solicitudes/{id}/resultado", requireAuth("resultados:registrar", a.handleCreateResultado))
	mux.HandleFunc("POST /api/solicitudes/{id}/resultado/validar", requireAuth("resultados:validar", a.handleValidateResultado))

	mux.HandleFunc("GET /api/notificaciones", requireAuth("notificaciones:ver", a.handleListNotificaciones))
	mux.HandleFunc("PATCH /api/notificaciones/{id}/leida", requireAuth("notificaciones:ver", a.handleMarkNotificacionLeida))

	// Reports and indicators: management only.
	mux.HandleFunc("GET /api/reportes/desempeno", requireAuth("reportes:ver", a.handleReporteDesempeno))
	mux.HandleFunc("GET /api/indicadores", requireAuth("indicadores:ver", a.handleReporteDesempeno))

	// Control panel: indicators plus the live backlog, for every role.
	mux.HandleFunc("GET /api/panel", requireAuth("panel:ver", a.handlePanel))

	// Scenario generator: management only, because it writes hundreds of rows.
	mux.HandleFunc("POST /api/simulador/escenario", requireAuth("config:gestionar", a.handleSimularEscenario))

	return withCORS(withLogging(withSession(a.Auth, mux)), a.CORSOrigin)
}

// handleHealth reports that the process is alive. It never touches the
// database, so it stays useful when the database is the thing that broke.
func handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// handleReady reports whether the database answers.
func (a *API) handleReady(w http.ResponseWriter, r *http.Request) {
	if a.Store != nil {
		if err := a.Store.Ping(); err != nil {
			writeError(w, http.StatusServiceUnavailable, "database_unavailable", err.Error())
			return
		}
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
}
