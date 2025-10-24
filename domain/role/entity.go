package role

import "time"

type Role struct {
	ID          string
	Name        string
	Description string
	CreatedAt   time.Time
}

type UserRole struct {
	UserID     string
	RoleID     int
	AssignedAt time.Time
}

func NewRole(name string, description string) *Role {
	return &Role{
		Name:        name,
		Description: description,
		CreatedAt:   time.Now(),
	}
}

func NewUserRole(userID string, roleID int) *UserRole {
	return &UserRole{
		UserID:     userID,
		RoleID:     roleID,
		AssignedAt: time.Now(),
	}
}

func (r *Role) Update(name string, description string) {
	r.Name = name
	r.Description = description
}

// Common role names (constants)
const (
	RoleAdmin     = "admin"
	RoleModerator = "moderator"
	RoleUser      = "user"
	RoleGuest     = "guest"
)

// IsSystemRole checks if the role is a system-defined role
func (r *Role) IsSystemRole() bool {
	systemRoles := []string{RoleAdmin, RoleModerator, RoleUser, RoleGuest}
	for _, sysRole := range systemRoles {
		if r.Name == sysRole {
			return true
		}
	}
	return false
}
