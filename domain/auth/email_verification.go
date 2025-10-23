package auth

import "time"

type EmailVerification struct {
	ID         int        `json:"id"`
	UserID     string     `json:"user_id"`
	Token      string     `json:"token"`
	ExpiresAt  time.Time  `json:"expires_at"`
	CreatedAt  time.Time  `json:"created_at"`
	VerifiedAt *time.Time `json:"verified_at,omitempty"`
	IsVerified bool       `json:"is_verified"`
}

// NewEmailVerification creates a new email verification
func NewEmailVerification(userID string, token string, expiresIn time.Duration) *EmailVerification {
	now := time.Now()
	return &EmailVerification{
		UserID:     userID,
		Token:      token,
		ExpiresAt:  now.Add(expiresIn),
		CreatedAt:  now,
		IsVerified: false,
	}
}

// IsExpired checks if the verification token has expired
func (e *EmailVerification) IsExpired() bool {
	return time.Now().After(e.ExpiresAt)
}

// Verify marks the email as verified
func (e *EmailVerification) Verify() {
	now := time.Now()
	e.VerifiedAt = &now
	e.IsVerified = true
}

// IsValid checks if the verification is valid (not expired and not used)
func (e *EmailVerification) IsValid() bool {
	return !e.IsExpired() && !e.IsVerified
}

// GetRemainingTime returns the remaining time until token expires
func (e *EmailVerification) GetRemainingTime() time.Duration {
	if e.IsExpired() {
		return 0
	}
	return time.Until(e.ExpiresAt)
}
