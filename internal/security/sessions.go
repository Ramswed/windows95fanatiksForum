package security

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"fmt"
	"time"

	"forum/internal/database"
	"forum/internal/types"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type SessionManager struct {
	config *SecurityConfig
}

func NewSessionManager(config *SecurityConfig) *SessionManager {
	return &SessionManager{
		config: config,
	}
}

func (sm *SessionManager) CreateSecureSession(userID string) (*types.Session, error) {
	sessionID, err := sm.generateSecureSessionID()
	if err != nil {
		return nil, fmt.Errorf("failed to generate session ID: %v", err)
	}

	token, err := sm.generateSecureToken()
	if err != nil {
		return nil, fmt.Errorf("failed to generate session token: %v", err)
	}

	hashedToken, err := bcrypt.GenerateFromPassword([]byte(token), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("failed to hash session token: %v", err)
	}

	expiresAt := time.Now().Add(sm.config.Sessions.MaxAge)

	if err := sm.cleanupUserSessions(userID); err != nil {
		return nil, fmt.Errorf("failed to cleanup user sessions: %v", err)
	}

	_, err = database.DB.Exec(`
		INSERT INTO sessions (id, user_id, token, expires_at, created_at) 
		VALUES (?, ?, ?, ?, ?)
	`, sessionID, userID, string(hashedToken), expiresAt, time.Now())
	if err != nil {
		return nil, fmt.Errorf("failed to create session: %v", err)
	}

	return &types.Session{
		ID:        sessionID,
		UserID:    userID,
		Token:     token,
		ExpiresAt: expiresAt,
	}, nil
}

func (sm *SessionManager) ValidateSession(sessionID string) (*types.User, error) {
	var session struct {
		UserID    string
		Token     string
		ExpiresAt time.Time
	}

	err := database.DB.QueryRow(`
		SELECT user_id, token, expires_at 
		FROM sessions 
		WHERE id = ? AND expires_at > ?
	`, sessionID, time.Now()).Scan(&session.UserID, &session.Token, &session.ExpiresAt)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("session not found or expired")
		}
		return nil, fmt.Errorf("failed to validate session: %v", err)
	}

	var user types.User
	err = database.DB.QueryRow(`
		SELECT id, username, email, role, created_at 
		FROM users 
		WHERE id = ?
	`, session.UserID).Scan(&user.ID, &user.Username, &user.Email, &user.Role, &user.CreatedAt)

	if err != nil {
		return nil, fmt.Errorf("failed to get user: %v", err)
	}

	return &user, nil
}

func (sm *SessionManager) ValidateSessionToken(sessionID, token string) (*types.User, error) {
	var session struct {
		UserID      string
		HashedToken string
		ExpiresAt   time.Time
	}

	err := database.DB.QueryRow(`
		SELECT user_id, token, expires_at 
		FROM sessions 
		WHERE id = ? AND expires_at > ?
	`, sessionID, time.Now()).Scan(&session.UserID, &session.HashedToken, &session.ExpiresAt)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("session not found or expired")
		}
		return nil, fmt.Errorf("failed to validate session: %v", err)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(session.HashedToken), []byte(token)); err != nil {
		return nil, fmt.Errorf("invalid session token")
	}

	var user types.User
	err = database.DB.QueryRow(`
		SELECT id, username, email, role, created_at 
		FROM users 
		WHERE id = ?
	`, session.UserID).Scan(&user.ID, &user.Username, &user.Email, &user.Role, &user.CreatedAt)

	if err != nil {
		return nil, fmt.Errorf("failed to get user: %v", err)
	}

	return &user, nil
}

func (sm *SessionManager) DeleteSession(sessionID string) error {
	_, err := database.DB.Exec("DELETE FROM sessions WHERE id = ?", sessionID)
	if err != nil {
		return fmt.Errorf("failed to delete session: %v", err)
	}

	return nil
}

func (sm *SessionManager) DeleteUserSessions(userID string) error {
	_, err := database.DB.Exec("DELETE FROM sessions WHERE user_id = ?", userID)
	if err != nil {
		return fmt.Errorf("failed to delete user sessions: %v", err)
	}

	return nil
}

func (sm *SessionManager) RefreshSession(sessionID string) error {
	newExpiresAt := time.Now().Add(sm.config.Sessions.MaxAge)

	_, err := database.DB.Exec(`
		UPDATE sessions 
		SET expires_at = ? 
		WHERE id = ? AND expires_at > ?
	`, newExpiresAt, sessionID, time.Now())

	if err != nil {
		return fmt.Errorf("failed to refresh session: %v", err)
	}

	return nil
}

func (sm *SessionManager) CleanupExpiredSessions() error {
	_, err := database.DB.Exec("DELETE FROM sessions WHERE expires_at < ?", time.Now())
	if err != nil {
		return fmt.Errorf("failed to cleanup expired sessions: %v", err)
	}

	return nil
}

func (sm *SessionManager) GetUserSessions(userID string) ([]types.Session, error) {
	rows, err := database.DB.Query(`
		SELECT id, user_id, token, expires_at 
		FROM sessions 
		WHERE user_id = ? AND expires_at > ?
		ORDER BY created_at DESC
	`, userID, time.Now())

	if err != nil {
		return nil, fmt.Errorf("failed to get user sessions: %v", err)
	}
	defer rows.Close()

	var sessions []types.Session
	for rows.Next() {
		var session types.Session
		err := rows.Scan(&session.ID, &session.UserID, &session.Token, &session.ExpiresAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan session: %v", err)
		}
		sessions = append(sessions, session)
	}

	return sessions, nil
}

func (sm *SessionManager) generateSecureSessionID() (string, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}

	return hex.EncodeToString(bytes), nil
}

func (sm *SessionManager) generateSecureToken() (string, error) {
	token := uuid.New().String()

	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}

	entropy := hex.EncodeToString(bytes)
	return token + entropy, nil
}

func (sm *SessionManager) cleanupUserSessions(userID string) error {
	var count int
	err := database.DB.QueryRow(`
		SELECT COUNT(*) 
		FROM sessions 
		WHERE user_id = ? AND expires_at > ?
	`, userID, time.Now()).Scan(&count)

	if err != nil {
		return fmt.Errorf("failed to count user sessions: %v", err)
	}

	if count >= sm.config.Sessions.MaxSessionsPerUser {
		_, err = database.DB.Exec(`
			DELETE FROM sessions 
			WHERE user_id = ? AND id IN (
				SELECT id FROM sessions 
				WHERE user_id = ? AND expires_at > ?
				ORDER BY created_at ASC 
				LIMIT ?
			)
		`, userID, userID, time.Now(), count-sm.config.Sessions.MaxSessionsPerUser+1)

		if err != nil {
			return fmt.Errorf("failed to cleanup user sessions: %v", err)
		}
	}

	return nil
}

func (sm *SessionManager) StartSessionCleanup() {
	ticker := time.NewTicker(sm.config.Sessions.CleanupInterval)
	go func() {
		for range ticker.C {
			if err := sm.CleanupExpiredSessions(); err != nil {
				fmt.Printf("Session cleanup error: %v\n", err)
			}
		}
	}()
}

func (sm *SessionManager) GetSessionStats() (map[string]interface{}, error) {
	var totalSessions int
	var activeSessions int
	var expiredSessions int

	err := database.DB.QueryRow("SELECT COUNT(*) FROM sessions").Scan(&totalSessions)
	if err != nil {
		return nil, fmt.Errorf("failed to count total sessions: %v", err)
	}

	err = database.DB.QueryRow("SELECT COUNT(*) FROM sessions WHERE expires_at > ?", time.Now()).Scan(&activeSessions)
	if err != nil {
		return nil, fmt.Errorf("failed to count active sessions: %v", err)
	}

	expiredSessions = totalSessions - activeSessions

	return map[string]interface{}{
		"total_sessions":   totalSessions,
		"active_sessions":  activeSessions,
		"expired_sessions": expiredSessions,
		"cleanup_interval": sm.config.Sessions.CleanupInterval.String(),
		"max_age":          sm.config.Sessions.MaxAge.String(),
		"max_per_user":     sm.config.Sessions.MaxSessionsPerUser,
	}, nil
}
