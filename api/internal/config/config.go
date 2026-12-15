// Package config loads runtime configuration from environment variables.
package config

import (
	"os"
	"time"
)

// Config holds every tunable value the API needs at startup.
type Config struct {
	// Addr is the address the HTTP server listens on, e.g. ":8080".
	Addr string
	// DBPath is the SQLite database file path.
	DBPath string
	// CORSOrigin is the exact origin allowed to call the API from a browser.
	CORSOrigin string
	// SessionTTL is how long a session stays valid.
	SessionTTL time.Duration
	// CookieSecure must be true behind HTTPS; false is required on plain HTTP.
	CookieSecure bool
}

// Load reads the environment, applying development defaults.
func Load() Config {
	return Config{
		Addr:         env("API_ADDR", ":8080"),
		DBPath:       env("DB_PATH", "clinica.db"),
		CORSOrigin:   env("CORS_ORIGIN", "http://localhost:5173"),
		SessionTTL:   envDuration("SESSION_TTL", 8*time.Hour),
		CookieSecure: env("COOKIE_SECURE", "false") == "true",
	}
}

func env(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}

func envDuration(key string, fallback time.Duration) time.Duration {
	raw, ok := os.LookupEnv(key)
	if !ok || raw == "" {
		return fallback
	}
	d, err := time.ParseDuration(raw)
	if err != nil || d <= 0 {
		return fallback
	}
	return d
}
