package auth

import "time"

type LoginAttempt struct {
	ID            int
	UserID        *string
	Email         string
	IPAddress     string
	UserAgent     string
	IsSuccessful  bool
	FailureReason *string
	AttemptedAt   time.Time
}

// NewLoginAttempt creates a new login attempt record
func NewLoginAttempt(email, ipAddress, userAgent string) *LoginAttempt {
	return &LoginAttempt{
		Email:        email,
		IPAddress:    ipAddress,
		UserAgent:    userAgent,
		IsSuccessful: false,
		AttemptedAt:  time.Now(),
	}
}

// MarkAsSuccess marks the login attempt as successful
func (l *LoginAttempt) MarkAsSuccess(userID string) {
	l.UserID = &userID
	l.IsSuccessful = true
	l.FailureReason = nil
}

// MarkAsFailed marks the login attempt as failed with a reason
func (l *LoginAttempt) MarkAsFailed(reason string) {
	l.IsSuccessful = false
	l.FailureReason = &reason
}

// Common failure reasons
const (
	FailureReasonInvalidCredentials = "invalid_credentials"
	FailureReasonUserNotFound       = "user_not_found"
	FailureReasonUserInactive       = "user_inactive"
	FailureReasonUserNotVerified    = "user_not_verified"
	FailureReasonAccountLocked      = "account_locked"
	FailureReasonTooManyAttempts    = "too_many_attempts"
)
