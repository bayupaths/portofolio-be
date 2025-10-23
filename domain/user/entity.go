package user

import "time"

type User struct {
	ID           string     `json:"id"`
	Username     string     `json:"username"`
	Email        string     `json:"email"`
	PasswordHash string     `json:"-"`
	FullName     string     `json:"full_name"`
	PhoneNumber  *string    `json:"phone_number,omitempty"`
	IsActive     bool       `json:"is_active"`
	IsVerified   bool       `json:"is_verified"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
	LastLogin    *time.Time `json:"last_login,omitempty"`
}

// NewUser creates a new user instance
func NewUser(username, email, passwordHash, fullName string) *User {
	now := time.Now()
	return &User{
		Username:     username,
		Email:        email,
		PasswordHash: passwordHash,
		FullName:     fullName,
		IsActive:     true,
		IsVerified:   false,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
}

// IsAccountValid checks if user account is valid for login
func (u *User) IsAccountValid() error {
	if !u.IsActive {
		return ErrUserInactive
	}
	if !u.IsVerified {
		return ErrUserNotVerified
	}
	return nil
}

// UpdateLastLoginTime updates the last login timestamp
func (u *User) UpdateLastLoginTime() {
	now := time.Now()
	u.LastLogin = &now
	u.UpdatedAt = now
}

// Verify marks the user as verified
func (u *User) Verify() {
	u.IsVerified = true
	u.UpdatedAt = time.Now()
}

// Activate activates the user account
func (u *User) Activate() {
	u.IsActive = true
	u.UpdatedAt = time.Now()
}

// Deactivate deactivates the user account
func (u *User) Deactivate() {
	u.IsActive = false
	u.UpdatedAt = time.Now()
}

// UpdateProfile updates user profile information
func (u *User) UpdateProfile(fullName string, phoneNumber *string) {
	u.FullName = fullName
	u.PhoneNumber = phoneNumber
	u.UpdatedAt = time.Now()
}

// UpdatePassword updates user password hash
func (u *User) UpdatePassword(passwordHash string) {
	u.PasswordHash = passwordHash
	u.UpdatedAt = time.Now()
}
