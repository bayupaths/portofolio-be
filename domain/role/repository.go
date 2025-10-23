package role

type Ropository interface {
	// Role CRUD operations
	Create(role *Role) error
	GetByID(id int) (*Role, error)
	GetByName(name string) (*Role, error)
	List() ([]*Role, error)
	Update(role *Role) error
	Delete(id int) error

	// Check existence
	ExistsByID(id int) (bool, error)
	ExistsByName(name string) (bool, error)

	// User-Role operations
	AssignRoleToUser(userID, roleID int) error
	RevokeRoleFromUser(userID, roleID int) error
	GetUserRoles(userID int) ([]*Role, error)
	GetRoleUsers(roleID int) ([]int, error) // Returns user IDs
	HasRole(userID, roleID int) (bool, error)
	HasRoleByName(userID int, roleName string) (bool, error)
	CountUserRoles(userID int) (int, error)

	// Bulk operations
	AssignMultipleRoles(userID int, roleIDs []int) error
	RevokeAllRoles(userID int) error
	GetUsersWithRole(roleName string) ([]int, error)
}
