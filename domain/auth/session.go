package auth

import "time"

type Session struct {
	ID             int       `json:"id"`
	UserID         string    `json:"user_id"`
	AccessTokenJTI string    `json:"access_token_jti"`
	IPAddress      string    `json:"ip_address"`
	UserAgent      string    `json:"user_agent"`
	CreatedAt      time.Time `json:"created_at"`
	ExpiresAt      time.Time `json:"expires_at"`
	LastActivity   time.Time `json:"last_activity"`
}

// NewSession creates a new session
func NewSession(userID string, tokenJTI, ipAddress, userAgent string, expiresIn time.Duration) *Session {
	now := time.Now()
	return &Session{
		UserID:         userID,
		AccessTokenJTI: tokenJTI,
		IPAddress:      ipAddress,
		UserAgent:      userAgent,
		CreatedAt:      now,
		ExpiresAt:      now.Add(expiresIn),
		LastActivity:   now,
	}
}

// IsExpired checks if the session has expired
func (s *Session) IsExpired() bool {
	return time.Now().After(s.ExpiresAt)
}

// UpdateActivity updates the last activity timestamp
func (s *Session) UpdateActivity() {
	s.LastActivity = time.Now()
}

// IsActive checks if session is still active (not expired and recently used)
func (s *Session) IsActive(inactivityThreshold time.Duration) bool {
	if s.IsExpired() {
		return false
	}

	return time.Since(s.LastActivity) < inactivityThreshold
}

// GetRemainingTime returns the remaining time until session expires
func (s *Session) GetRemainingTime() time.Duration {
	if s.IsExpired() {
		return 0
	}
	return time.Until(s.ExpiresAt)
}
