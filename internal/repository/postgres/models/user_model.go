package models

import (
	"time"

	"github.com/bayupaths/portofolio-be/domain/user"
	"gorm.io/gorm"
)

type UserModel struct {
	ID           string         `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	Username     string         `gorm:"type:varchar(50);uniqueIndex;not null"`
	Email        string         `gorm:"type:varchar(100);uniqueIndex;not null"`
	PasswordHash string         `gorm:"type:varchar(255);not null;column:password_hash"`
	FullName     string         `gorm:"type:varchar(100);not null;column:full_name"`
	PhoneNumber  *string        `gorm:"type:varchar(20);column:phone_number"`
	IsActive     bool           `gorm:"type:boolean;default:true;not null;column:is_active"`
	IsVerified   bool           `gorm:"type:boolean;default:false;not null;column:is_verified"`
	CreatedAt    time.Time      `gorm:"type:timestamp;not null;default:CURRENT_TIMESTAMP;column:created_at"`
	UpdatedAt    time.Time      `gorm:"type:timestamp;not null;default:CURRENT_TIMESTAMP;column:updated_at"`
	LastLogin    *time.Time     `gorm:"type:timestamp;column:last_login"`
	DeletedAt    gorm.DeletedAt `gorm:"index;column:deleted_at"`
}

func (m *UserModel) TableName() string {
	return "users"
}

func (m *UserModel) ToDomain() *user.User {
	return &user.User{
		ID:           m.ID,
		Username:     m.Username,
		Email:        m.Email,
		PasswordHash: m.PasswordHash,
		FullName:     m.FullName,
		PhoneNumber:  m.PhoneNumber,
		IsActive:     m.IsActive,
		IsVerified:   m.IsVerified,
		CreatedAt:    m.CreatedAt,
		UpdatedAt:    m.UpdatedAt,
		LastLogin:    m.LastLogin,
	}
}

func (m *UserModel) FromDomain(u *user.User) {
	m.ID = u.ID
	m.Username = u.Username
	m.Email = u.Email
	m.PasswordHash = u.PasswordHash
	m.FullName = u.FullName
	m.PhoneNumber = u.PhoneNumber
	m.IsActive = u.IsActive
	m.IsVerified = u.IsVerified
	m.CreatedAt = u.CreatedAt
	m.UpdatedAt = u.UpdatedAt
	m.LastLogin = u.LastLogin
}

// ToUserModel converts domain User to UserModel (helper function)
func ToUserModel(u *user.User) *UserModel {
	model := &UserModel{}
	model.FromDomain(u)
	return model
}

func ToDomainList(models []*UserModel) []*user.User {
	users := make([]*user.User, len(models))
	for i, model := range models {
		users[i] = model.ToDomain()
	}
	return users
}
