package auth

import "time"

type RefreshToken struct {
	ID        int        `json:"id"`
	UserID    string     `json:"user_id"`
	Token     string     `json:"token"`
	ExpiresAt time.Time  `json:"expires_at"`
	CreatedAt time.Time  `json:"created_at"`
	RevokedAt *time.Time `json:"revoked_at,omitempty"`
	IsRevoked bool       `json:"is_revoked"`
	IPAddress string     `json:"ip_address"`
	UserAgent string     `json:"user_agent"`
}

// NewRefreshToken creates a new refresh token
func NewRefreshToken(userID string, token, ipAddress, userAgent string, expiresIn time.Duration) *RefreshToken {
	now := time.Now()
	return &RefreshToken{
		UserID:    userID,
		Token:     token,
		ExpiresAt: now.Add(expiresIn),
		CreatedAt: now,
		IsRevoked: false,
		IPAddress: ipAddress,
		UserAgent: userAgent,
	}
}

// IsExpired checks if the refresh token has expired
func (r *RefreshToken) IsExpired() bool {
	return time.Now().After(r.ExpiresAt)
}

// Revoke revokes the refresh token
func (r *RefreshToken) Revoke() {
	now := time.Now()
	r.RevokedAt = &now
	r.IsRevoked = true
}

// IsValid checks if the token is valid (not expired and not revoked)
func (r *RefreshToken) IsValid() bool {
	return !r.IsExpired() && !r.IsRevoked
}

// GetRemainingTime returns the remaining time until token expires
func (r *RefreshToken) GetRemainingTime() time.Duration {
	if r.IsExpired() {
		return 0
	}
	return time.Until(r.ExpiresAt)
}

// ShouldRotate checks if the token should be rotated (e.g., older than 7 days)
func (r *RefreshToken) ShouldRotate(rotationThreshold time.Duration) bool {
	return time.Since(r.CreatedAt) > rotationThreshold
}
