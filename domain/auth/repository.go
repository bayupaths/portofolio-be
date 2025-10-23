package auth

import "time"

// SessionRepository defines session data access operations
type SessionRepository interface {
	Create(session *Session) error
	GetByID(id int) (*Session, error)
	GetByTokenJTI(tokenJTI string) (*Session, error)
	GetUserSessions(userID string) ([]*Session, error)
	UpdateActivity(id int) error
	Delete(id int) error
	DeleteByUserID(userID string) error
	DeleteExpired() error
	DeleteInactive(threshold time.Duration) error
}

// EmailVerificationRepository defines email verification data access
type EmailVerificationRepository interface {
	Create(verification *EmailVerification) error
	GetByToken(token string) (*EmailVerification, error)
	GetByUserID(userID string) (*EmailVerification, error)
	MarkAsVerified(id int) error
	Delete(id int) error
	DeleteByUserID(userID string) error
	DeleteExpired() error
}

// PasswordResetRepository defines password reset data access
type PasswordResetRepository interface {
	Create(reset *PasswordReset) error
	GetByToken(token string) (*PasswordReset, error)
	GetByUserID(userID string) ([]*PasswordReset, error)
	MarkAsUsed(id int) error
	Delete(id int) error
	DeleteByUserID(userID string) error
	DeleteExpired() error
	RevokeAllByUserID(userID string) error
}

// LoginAttemptRepository defines login attempt data access
type LoginAttemptRepository interface {
	Create(attempt *LoginAttempt) error
	GetByID(id int) (*LoginAttempt, error)
	GetByUserID(userID string, limit int) ([]*LoginAttempt, error)
	GetByEmail(email string, limit int) ([]*LoginAttempt, error)
	GetByIPAddress(ipAddress string, since time.Time) ([]*LoginAttempt, error)
	CountFailedAttempts(email string, since time.Time) (int, error)
	CountFailedAttemptsByIP(ipAddress string, since time.Time) (int, error)
	DeleteOldAttempts(before time.Time) error
}

// RefreshTokenRepository defines refresh token data access
type RefreshTokenRepository interface {
	Create(token *RefreshToken) error
	GetByToken(token string) (*RefreshToken, error)
	GetByUserID(userID string) ([]*RefreshToken, error)
	Revoke(id int) error
	RevokeByToken(token string) error
	RevokeAllByUserID(userID string) error
	Delete(id int) error
	DeleteByUserID(userID string) error
	DeleteExpired() error
	DeleteRevoked() error
	CountActiveTokens(userID string) (int, error)
}
