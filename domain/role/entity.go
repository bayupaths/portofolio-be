package role

import "time"

type Role struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
}

type UserRole struct {
	UserID     string    `json:"user_id"`
	RoleID     int       `json:"role_id"`
	AssignedAt time.Time `json:"assigned_at"`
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
