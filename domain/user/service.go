package user

// Service defines business logic operations for users
type Service interface {
	// Authentication
	Register(username, email, password, fullName string, phoneNumber *string) (*User, error)
	Login(emailOrUsername, password string) (*User, error)
	Logout(userID int) error

	// Profile management
	GetProfile(userID int) (*User, error)
	UpdateProfile(userID int, fullName string, phoneNumber *string) error
	GetUserByEmail(email string) (*User, error)
	GetUserByUsername(username string) (*User, error)

	// Password management
	ChangePassword(userID int, oldPassword, newPassword string) error
	RequestPasswordReset(email string) error
	ResetPassword(token, newPassword string) error
	ValidatePassword(password string) error

	// Account management
	ActivateUser(userID int) error
	DeactivateUser(userID int) error
	VerifyEmail(userID int) error
	ResendVerificationEmail(userID int) error
	DeleteAccount(userID int) error

	// Admin operations
	ListUsers(limit, offset int) ([]*User, error)
	SearchUsers(query string, limit, offset int) ([]*User, error)
	GetUserStats() (*UserStats, error)
}

// UserStats represents user statistics
type UserStats struct {
	TotalUsers      int64
	ActiveUsers     int64
	VerifiedUsers   int64
	UnverifiedUsers int64
	InactiveUsers   int64
}
