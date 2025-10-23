package role

type Service interface {
	// Role management
	CreateRole(name, description string) (*Role, error)
	GetRole(id int) (*Role, error)
	GetRoleByName(name string) (*Role, error)
	ListRoles() ([]*Role, error)
	UpdateRole(id int, name, description string) error
	DeleteRole(id int) error

	// User-Role management
	AssignRole(userID, roleID int) error
	AssignRoleByName(userID int, roleName string) error
	RevokeRole(userID, roleID int) error
	RevokeRoleByName(userID int, roleName string) error
	GetUserRoles(userID int) ([]*Role, error)
	CheckUserHasRole(userID int, roleName string) (bool, error)
	CheckUserHasAnyRole(userID int, roleNames []string) (bool, error)
	CheckUserHasAllRoles(userID int, roleNames []string) (bool, error)

	// Bulk operations
	AssignMultipleRoles(userID int, roleNames []string) error
	SyncUserRoles(userID int, roleNames []string) error // Replace all roles

	// Statistics
	GetRoleStats(roleID int) (*RoleStats, error)
}

// RoleStats represents role statistics
type RoleStats struct {
	RoleID    int
	RoleName  string
	UserCount int
	CreatedAt string
}
