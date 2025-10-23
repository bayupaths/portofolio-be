package auth

import "time"

// Service defines business logic operations for authentication
type Service interface {
	// Session management
	CreateSession(userID string, tokenJTI, ipAddress, userAgent string) (*Session, error)
	GetSession(tokenJTI string) (*Session, error)
	GetUserSessions(userID string) ([]*Session, error)
	RefreshSession(tokenJTI string) error
	RevokeSession(tokenJTI string) error
	RevokeAllUserSessions(userID string) error
	CleanupExpiredSessions() error

	// Email verification
	CreateEmailVerification(userID string) (*EmailVerification, error)
	VerifyEmail(token string) error
	ResendEmailVerification(userID string) error
	CleanupExpiredVerifications() error

	// Password reset
	RequestPasswordReset(email string) (*PasswordReset, error)
	ValidateResetToken(token string) error
	ResetPassword(token, newPassword string) error
	CleanupExpiredResets() error

	// Login attempts
	RecordLoginAttempt(email, ipAddress, userAgent string, success bool, reason string) error
	CheckLoginAttempts(email string) error
	CheckIPAttempts(ipAddress string) error
	GetUserLoginHistory(userID string, limit int) ([]*LoginAttempt, error)
	CleanupOldLoginAttempts(olderThan time.Duration) error

	// Refresh tokens
	CreateRefreshToken(userID string, ipAddress, userAgent string) (*RefreshToken, error)
	ValidateRefreshToken(token string) (*RefreshToken, error)
	RefreshAccessToken(refreshToken string) (newAccessToken, newRefreshToken string, err error)
	RevokeRefreshToken(token string) error
	RevokeAllUserRefreshTokens(userID string) error
	CleanupExpiredRefreshTokens() error

	// Security
	IsAccountLocked(email string) (bool, error)
	UnlockAccount(email string) error
	GetSecurityStats(userID string) (*SecurityStats, error)
}

// SecurityStats represents security statistics for a user
type SecurityStats struct {
	ActiveSessions      int
	ActiveRefreshTokens int
	FailedLoginAttempts int
	LastLoginIP         string
	LastLoginAt         *time.Time
	IsLocked            bool
}
