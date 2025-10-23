package user

import (
	"regexp"
	"strings"
	"unicode"
)

var (
	// Email regex pattern
	emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)

	// Username regex: alphanumeric and underscore, 3-30 characters
	usernameRegex = regexp.MustCompile(`^[a-zA-Z0-9_]{3,30}$`)
)

// ValidateEmail validates email format
func ValidateEmail(email string) error {
	email = strings.TrimSpace(email)
	if email == "" {
		return ErrEmptyField
	}
	if !emailRegex.MatchString(email) {
		return ErrInvalidEmail
	}
	return nil
}

// ValidateUsername validates username format
func ValidateUsername(username string) error {
	username = strings.TrimSpace(username)
	if username == "" {
		return ErrEmptyField
	}
	if !usernameRegex.MatchString(username) {
		return ErrInvalidUsername
	}
	return nil
}

// ValidatePassword validates password strength
func ValidatePassword(password string) error {
	if password == "" {
		return ErrEmptyField
	}

	if len(password) < 8 {
		return ErrPasswordTooShort
	}

	var (
		hasUpper   = false
		hasLower   = false
		hasNumber  = false
		hasSpecial = false
	)

	for _, char := range password {
		switch {
		case unicode.IsUpper(char):
			hasUpper = true
		case unicode.IsLower(char):
			hasLower = true
		case unicode.IsNumber(char):
			hasNumber = true
		case unicode.IsPunct(char) || unicode.IsSymbol(char):
			hasSpecial = true
		}
	}

	// Require at least 3 out of 4 character types
	strengthCount := 0
	if hasUpper {
		strengthCount++
	}
	if hasLower {
		strengthCount++
	}
	if hasNumber {
		strengthCount++
	}
	if hasSpecial {
		strengthCount++
	}

	if strengthCount < 3 {
		return ErrWeakPassword
	}

	return nil
}

// ValidateFullName validates full name
func ValidateFullName(fullName string) error {
	fullName = strings.TrimSpace(fullName)
	if fullName == "" {
		return ErrEmptyField
	}
	if len(fullName) < 2 {
		return ErrInvalidUsername
	}
	return nil
}

// ValidatePhoneNumber validates phone number format (optional)
func ValidatePhoneNumber(phoneNumber *string) error {
	if phoneNumber == nil || *phoneNumber == "" {
		return nil // Phone number is optional
	}

	phone := strings.TrimSpace(*phoneNumber)
	if len(phone) < 10 || len(phone) > 15 {
		return ErrInvalidUsername
	}

	return nil
}
