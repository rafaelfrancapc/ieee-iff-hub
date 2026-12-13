package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"time"
)

const (
	SessionCookieName = "hub_admin_session"
	sessionTTL        = 8 * time.Hour
)

// Session represents a validated admin session.
type Session struct {
	Username    string
	DisplayName string
	CSRFToken   string
	ExpiresAt   time.Time
}

// SessionManager manages opaque admin session tokens stored hashed in SQLite.
type SessionManager struct {
	db *sql.DB
}

// NewSessionManager creates a SessionManager backed by SQLite.
func NewSessionManager(db *sql.DB) *SessionManager {
	return &SessionManager{db: db}
}

// Create generates a new session and returns the raw cookie token and CSRF token.
func (m *SessionManager) Create(username, displayName string) (string, string, error) {
	rawToken, err := randomHex(32)
	if err != nil {
		return "", "", err
	}
	csrfToken, err := randomHex(32)
	if err != nil {
		return "", "", err
	}

	now := time.Now().UTC()
	expires := now.Add(sessionTTL)
	hash := hashToken(rawToken)

	_, err = m.db.Exec(
		`INSERT INTO admin_sessions (token_hash, username, display_name, csrf_token, created_at, expires_at)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		hash, username, displayName, csrfToken, now.Format(time.RFC3339), expires.Format(time.RFC3339),
	)
	if err != nil {
		return "", "", err
	}
	return rawToken, csrfToken, nil
}

// Validate checks a raw cookie token and returns the active session if valid.
func (m *SessionManager) Validate(rawToken string) (Session, bool) {
	if rawToken == "" {
		return Session{}, false
	}
	hash := hashToken(rawToken)

	var sess Session
	var expStr string
	err := m.db.QueryRow(
		`SELECT username, display_name, csrf_token, expires_at FROM admin_sessions WHERE token_hash = ?`,
		hash,
	).Scan(&sess.Username, &sess.DisplayName, &sess.CSRFToken, &expStr)
	if errors.Is(err, sql.ErrNoRows) || err != nil {
		return Session{}, false
	}

	exp, err := time.Parse(time.RFC3339, expStr)
	if err != nil || time.Now().UTC().After(exp) {
		_ = m.Delete(rawToken)
		return Session{}, false
	}
	sess.ExpiresAt = exp
	return sess, true
}

// Delete removes a session by raw token.
func (m *SessionManager) Delete(rawToken string) error {
	if rawToken == "" {
		return nil
	}
	_, err := m.db.Exec(`DELETE FROM admin_sessions WHERE token_hash = ?`, hashToken(rawToken))
	return err
}

// CleanupExpired deletes expired sessions from SQLite.
func (m *SessionManager) CleanupExpired() {
	now := time.Now().UTC().Format(time.RFC3339)
	_, _ = m.db.Exec(`DELETE FROM admin_sessions WHERE expires_at <= ?`, now)
}

func hashToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func randomHex(numBytes int) (string, error) {
	b := make([]byte, numBytes)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
