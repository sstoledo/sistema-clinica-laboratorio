package httpapi

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"clinica/api/internal/store"
)

// handleReporteDesempeno returns the performance report of a period: the
// baseline from the process document against the values the system computed.
func (a *API) handleReporteDesempeno(w http.ResponseWriter, r *http.Request) {
	periodo, err := parsePeriodo(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_period", err.Error())
		return
	}

	reporte, err := a.Store.ReporteDesempeno(r.Context(), periodo)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "report_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, reporte)
}

// parsePeriodo reads desde/hasta/escenario. Dates are inclusive days; the range
// is converted to a half-open interval so two adjacent months never share a row.
func parsePeriodo(r *http.Request) (store.Periodo, error) {
	// A report defaults to the whole history: it is read after the fact.
	return parsePeriodoDesde(r, "2020-01-01")
}

// parsePeriodoDesde is parsePeriodo with a caller-chosen lower bound. The panel
// uses the current month; the report uses the whole history.
func parsePeriodoDesde(r *http.Request, desdeDefault string) (store.Periodo, error) {
	q := r.URL.Query()

	escenario := q.Get("escenario")
	if escenario == "" {
		escenario = "real"
	}
	if escenario != "real" && escenario != "simulated" {
		return store.Periodo{}, errors.New("El escenario debe ser real o simulado")
	}

	desdeRaw := q.Get("desde")
	if desdeRaw == "" {
		desdeRaw = desdeDefault
	}
	hastaRaw := q.Get("hasta")
	if hastaRaw == "" {
		hastaRaw = time.Now().UTC().Format("2006-01-02")
	}

	desde, _, err := parseDayOrInstant(desdeRaw)
	if err != nil {
		return store.Periodo{}, err
	}
	hasta, isDate, err := parseDayOrInstant(hastaRaw)
	if err != nil {
		return store.Periodo{}, err
	}
	if isDate {
		hasta = hasta.Add(24 * time.Hour)
	}
	if !hasta.After(desde) {
		return store.Periodo{}, errors.New("La fecha hasta debe ser posterior a la fecha desde")
	}

	return store.Periodo{Desde: desde, Hasta: hasta, Escenario: escenario}, nil
}

// parseDayOrInstant accepts a bare date or an RFC 3339 timestamp and reports
// which shape it was, because a date range end is exclusive.
func parseDayOrInstant(raw string) (time.Time, bool, error) {
	raw = strings.TrimSpace(raw)
	if t, err := time.Parse("2006-01-02", raw); err == nil {
		return t, true, nil
	}
	if t, err := time.Parse(time.RFC3339, raw); err == nil {
		return t.UTC(), false, nil
	}
	return time.Time{}, false, errors.New("Se esperaba una fecha (AAAA-MM-DD) o una marca de tiempo RFC 3339")
}
