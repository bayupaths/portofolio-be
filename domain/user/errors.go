package user

import "errors"

var (
	// Authentication errors
	ErrUserNotFound       = errors.New("user not found")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrUserInactive       = errors.New("user account is inactive")
	ErrUserNotVerified    = errors.New("user email not verified")

	// Registration errors
	ErrUserAlreadyExists   = errors.New("user already exists")
	ErrEmailAlreadyUsed    = errors.New("email already in use")
	ErrUsernameAlreadyUsed = errors.New("username already taken")

	// Validation errors
	ErrInvalidEmail     = errors.New("invalid email format")
	ErrInvalidUsername  = errors.New("invalid username")
	ErrWeakPassword     = errors.New("password too weak")
	ErrPasswordTooShort = errors.New("password must be at least 8 characters")
	ErrPasswordMismatch = errors.New("password confirmation does not match")
	ErrEmptyField       = errors.New("required field is empty")

	// Operation errors
	ErrUpdateFailed = errors.New("failed to update user")
	ErrDeleteFailed = errors.New("failed to delete user")
	ErrCreateFailed = errors.New("failed to create user")
)
