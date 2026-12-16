// Package auth owns the session lifecycle and the permission checks. It has no
// HTTP knowledge beyond the cookie name: handlers translate its results.
package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"clinica/api/internal/store"
)

// CookieName is the session cookie name.
const CookieName = "sid"

// ErrInvalidCredentials is returned for unknown email or wrong password.
// Callers must not distinguish the two cases.
var ErrInvalidCredentials = errors.New("credenciales no válidas")

// ErrInactive is returned when the account exists but is disabled.
var ErrInactive = errors.New("cuenta desactivada")

// ErrNoSession is returned when a cookie carries no live session.
var ErrNoSession = errors.New("sin sesión")

// Session is an authenticated user plus the permissions of its role.
type Session struct {
	Usuario   store.Usuario
	Permisos  []string
	ExpiraEn  time.Time
	TokenHash string
}

// Can reports whether the session holds a permission. The list is short (a
// handful of entries), so a linear scan is the simplest correct thing.
func (s Session) Can(permiso string) bool {
	for _, p := range s.Permisos {
		if p == permiso {
			return true
		}
	}
	return false
}

// Service creates and validates sessions.
type Service struct {
	store *store.Store
	ttl   time.Duration
}

// New builds a session service.
func New(st *store.Store, ttl time.Duration) *Service {
	if ttl <= 0 {
		ttl = 8 * time.Hour
	}
	return &Service{store: st, ttl: ttl}
}

// TTL is the configured session lifetime.
func (s *Service) TTL() time.Duration { return s.ttl }

// Login verifies credentials and creates a new session. The returned token is
// the only copy that exists: the database stores its SHA-256.
func (s *Service) Login(ctx context.Context, email, password string) (string, Session, error) {
	email = strings.ToLower(strings.TrimSpace(email))

	u, err := s.store.UserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			// Hash anyway so a missing user and a wrong password take the same
			// time; otherwise the response time enumerates accounts.
			verifyDummy(password)
			return "", Session{}, ErrInvalidCredentials
		}
		return "", Session{}, fmt.Errorf("login lookup: %w", err)
	}

	if !store.VerifyPassword(u.PasswordHash, password) {
		return "", Session{}, ErrInvalidCredentials
	}
	if !u.Activo {
		return "", Session{}, ErrInactive
	}

	permisos, err := s.store.PermissionsByRole(ctx, u.RolID)
	if err != nil {
		return "", Session{}, err
	}

	token, hash, err := newToken()
	if err != nil {
		return "", Session{}, err
	}

	expira := time.Now().UTC().Add(s.ttl)
	if err := s.store.CreateSession(ctx, hash, u.ID, expira); err != nil {
		return "", Session{}, err
	}
	// Opportunistic cleanup: cheap and keeps the table from growing forever.
	_ = s.store.DeleteExpiredSessions(ctx)

	return token, newSession(u, permisos, hash, expira), nil
}

// Authenticate resolves a raw cookie token to a live session.
func (s *Service) Authenticate(ctx context.Context, token string) (Session, error) {
	token = strings.TrimSpace(token)
	if token == "" {
		return Session{}, ErrNoSession
	}
	hash := hashToken(token)

	u, err := s.store.SessionUser(ctx, hash)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return Session{}, ErrNoSession
		}
		return Session{}, fmt.Errorf("authenticate: %w", err)
	}
	if !u.Activo {
		return Session{}, ErrNoSession
	}

	permisos, err := s.store.PermissionsByRole(ctx, u.RolID)
	if err != nil {
		return Session{}, err
	}
	return newSession(u, permisos, hash, time.Time{}), nil
}

// Logout destroys the session server side, so the cookie stops working
// immediately even if it is replayed.
func (s *Service) Logout(ctx context.Context, token string) error {
	if strings.TrimSpace(token) == "" {
		return nil
	}
	return s.store.DeleteSession(ctx, hashToken(token))
}

func newSession(u store.Usuario, permisos []string, hash string, expira time.Time) Session {
	return Session{Usuario: u, Permisos: permisos, ExpiraEn: expira, TokenHash: hash}
}

func newToken() (string, string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", "", fmt.Errorf("generate session token: %w", err)
	}
	token := hex.EncodeToString(buf)
	return token, hashToken(token), nil
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// dummyHash is a valid argon2id hash of a random password. It exists so the
// unknown-email path can spend the same CPU as the real verification path.
var dummyHash = func() string {
	h, err := store.HashPassword("timing-equalisation-placeholder")
	if err != nil {
		return ""
	}
	return h
}()

func verifyDummy(password string) {
	if dummyHash == "" {
		return
	}
	store.VerifyPassword(dummyHash, password)
}
