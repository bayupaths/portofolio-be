package role

import "errors"

var (
	// Role errors
	ErrRoleNotFound        = errors.New("role not found")
	ErrRoleAlreadyExists   = errors.New("role already exists")
	ErrRoleNameEmpty       = errors.New("role name cannot be empty")
	ErrInvalidRoleName     = errors.New("invalid role name")
	ErrSystemRoleProtected = errors.New("system role cannot be modified or deleted")

	// User-Role assignment errors
	ErrUserRoleNotFound      = errors.New("user role assignment not found")
	ErrUserRoleAlreadyExists = errors.New("user already has this role")
	ErrCannotRemoveLastRole  = errors.New("cannot remove user's last role")
	ErrInvalidUserID         = errors.New("invalid user ID")
	ErrInvalidRoleID         = errors.New("invalid role ID")

	// Operation errors
	ErrCreateRoleFailed = errors.New("failed to create role")
	ErrUpdateRoleFailed = errors.New("failed to update role")
	ErrDeleteRoleFailed = errors.New("failed to delete role")
	ErrAssignRoleFailed = errors.New("failed to assign role")
	ErrRevokeRoleFailed = errors.New("failed to revoke role")
)
