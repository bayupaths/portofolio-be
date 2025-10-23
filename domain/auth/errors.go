// domain/auth/errors.go
package auth

import "errors"

var (
	// Session errors
	ErrSessionNotFound     = errors.New("session not found")
	ErrSessionExpired      = errors.New("session has expired")
	ErrSessionInactive     = errors.New("session is inactive")
	ErrInvalidSession      = errors.New("invalid session")
	ErrSessionCreateFailed = errors.New("failed to create session")

	// Token errors
	ErrInvalidToken        = errors.New("invalid token")
	ErrTokenExpired        = errors.New("token has expired")
	ErrTokenAlreadyUsed    = errors.New("token has already been used")
	ErrTokenNotFound       = errors.New("token not found")
	ErrTokenRevoked        = errors.New("token has been revoked")
	ErrTokenGenerateFailed = errors.New("failed to generate token")

	// Email verification errors
	ErrVerificationNotFound    = errors.New("verification not found")
	ErrVerificationExpired     = errors.New("verification token has expired")
	ErrVerificationAlreadyUsed = errors.New("verification already completed")
	ErrEmailAlreadyVerified    = errors.New("email is already verified")
	ErrVerificationSendFailed  = errors.New("failed to send verification email")

	// Password reset errors
	ErrResetTokenNotFound    = errors.New("reset token not found")
	ErrResetTokenExpired     = errors.New("reset token has expired")
	ErrResetTokenAlreadyUsed = errors.New("reset token has already been used")
	ErrResetRequestFailed    = errors.New("failed to request password reset")

	// Login attempt errors
	ErrTooManyLoginAttempts = errors.New("too many failed login attempts")
	ErrAccountLocked        = errors.New("account is locked due to failed login attempts")
	ErrLoginAttemptFailed   = errors.New("failed to record login attempt")

	// Refresh token errors
	ErrRefreshTokenNotFound = errors.New("refresh token not found")
	ErrRefreshTokenExpired  = errors.New("refresh token has expired")
	ErrRefreshTokenRevoked  = errors.New("refresh token has been revoked")
	ErrRefreshTokenInvalid  = errors.New("invalid refresh token")
	ErrRefreshFailed        = errors.New("failed to refresh token")

	// Authentication errors
	ErrUnauthorized         = errors.New("unauthorized")
	ErrAuthenticationFailed = errors.New("authentication failed")
	ErrInvalidCredentials   = errors.New("invalid credentials")
)
