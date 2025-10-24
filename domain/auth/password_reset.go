package auth

import "time"

// PasswordReset represents a password reset token
type PasswordReset struct {
	ID        int
	UserID    string
	Token     string
	ExpiresAt time.Time
	CreatedAt time.Time
	UsedAt    *time.Time
	IsUsed    bool
}

// NewPasswordReset creates a new password reset token
func NewPasswordReset(userID string, token string, expiresIn time.Duration) *PasswordReset {
	now := time.Now()
	return &PasswordReset{
		UserID:    userID,
		Token:     token,
		ExpiresAt: now.Add(expiresIn),
		CreatedAt: now,
		IsUsed:    false,
	}
}

// IsExpired checks if the reset token has expired
func (p *PasswordReset) IsExpired() bool {
	return time.Now().After(p.ExpiresAt)
}

// MarkAsUsed marks the token as used
func (p *PasswordReset) MarkAsUsed() {
	now := time.Now()
	p.UsedAt = &now
	p.IsUsed = true
}

// IsValid checks if the token is valid (not expired and not used)
func (p *PasswordReset) IsValid() bool {
	return !p.IsExpired() && !p.IsUsed
}

// GetRemainingTime returns the remaining time until token expires
func (p *PasswordReset) GetRemainingTime() time.Duration {
	if p.IsExpired() {
		return 0
	}
	return time.Until(p.ExpiresAt)
}
