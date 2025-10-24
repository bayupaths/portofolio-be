package user

import "time"

type Repository interface {
	// write operations
	Create(user *User) error

	// read operations
	GetByID(id string) (*User, error)
	GetByEmail(email string) (*User, error)
	GetByUsername(username string) (*User, error)
	List(limit, offset int) ([]*User, error)
	Count() (int64, error)

	// update operations
	Update(user *User) error
	UpdatePassword(userID, newPasswordHash string) error
	UpdateLastLogin(userID, lastLogin time.Time) error
	SetVerified(userID string) error
	SetActive(userID string, isActive bool) error

	// delete operations
	Delete(id string) error
	SoftDelete(id string) error

	// check existence
	ExistsByEmail(email string) (bool, error)
	ExistsByUsername(username string) (bool, error)
	ExistsByID(id string) (bool, error)

	// search operations
	SearchByUsername(username string, limit, offset int) ([]*User, error)
	SearchByEmail(query string, limit, offset int) ([]*User, error)

	// filter operations
	GetActiveUsers(limit, offset int) ([]*User, error)
	GetVerifiedUsers(limit, offset int) ([]*User, error)
	GetUnverifiedUsers(limit, offset int) ([]*User, error)
}
