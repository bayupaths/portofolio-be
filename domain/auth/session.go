package auth

import "time"

type Session struct {
	ID             int
	UserID         string
	AccessTokenJTI string
	IPAddress      string
	UserAgent      string
	CreatedAt      time.Time
	ExpiresAt      time.Time
	LastActivity   time.Time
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
