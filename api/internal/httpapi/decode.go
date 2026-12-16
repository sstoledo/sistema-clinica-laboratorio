package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"
)

// decodeJSON reads a size-limited JSON body and rejects unknown fields, so a
// typo in the frontend fails loudly instead of being silently ignored.
func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return err
	}
	if dec.More() {
		return errors.New("Datos adicionales inesperados en el cuerpo de la solicitud")
	}
	return nil
}

// isUniqueViolation reports whether err is a UNIQUE constraint failure. The
// driver reports it as text, so this is a string check by design.
func isUniqueViolation(err error) bool {
	return err != nil && strings.Contains(err.Error(), "UNIQUE constraint failed")
}

// parseFecha accepts either a bare date (2026-12-13) or a full RFC 3339
// timestamp and normalises it to UTC RFC 3339, which is the only format the
// database stores. An empty string means "not provided".
func parseFecha(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", nil
	}
	if t, err := time.Parse(time.RFC3339, raw); err == nil {
		return t.UTC().Format(time.RFC3339), nil
	}
	t, err := time.Parse("2006-01-02", raw)
	if err != nil {
		return "", errors.New("Se esperaba una fecha (AAAA-MM-DD) o una marca de tiempo RFC 3339")
	}
	return t.UTC().Format(time.RFC3339), nil
}

// actorID returns the authenticated user id, or "" when anonymous.
func actorID(r *http.Request) string {
	if s, ok := sessionFrom(r.Context()); ok {
		return s.Usuario.ID
	}
	return ""
}
