package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/bayupaths/portofolio-be/domain/user"
	"github.com/bayupaths/portofolio-be/internal/infrastructure/database"
	"github.com/bayupaths/portofolio-be/internal/repository/postgres/models"
	"gorm.io/gorm"
)

type userRepository struct {
	db *gorm.DB
}

func NewUserRepository() user.Repository {
	return &userRepository{
		db: database.GetDB(),
	}
}

// =============== Helper Methods ===============

// helper: find one record by field
func (r *userRepository) findOneByField(ctx context.Context, field string, value interface{}) (*user.User, error) {
	var m models.UserModel
	if err := r.db.WithContext(ctx).
		Where(fmt.Sprintf("%s = ?", field), value).
		First(&m).Error; err != nil {
		return nil, err
	}
	return m.ToDomain(), nil
}

// helper: check if record exists
func (r *userRepository) existsByField(ctx context.Context, field string, value interface{}) (bool, error) {
	var count int64
	if err := r.db.WithContext(ctx).
		Model(&models.UserModel{}).
		Where(fmt.Sprintf("%s = ?", field), value).
		Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

// helper: search record by field using ILIKE
func (r *userRepository) searchByField(ctx context.Context, field, query string, limit, offset int) ([]*user.User, error) {
	var modelsList []*models.UserModel
	if err := r.db.WithContext(ctx).
		Where(fmt.Sprintf("%s ILIKE ?", field), "%"+query+"%").
		Limit(limit).
		Offset(offset).
		Find(&modelsList).Error; err != nil {
		return nil, err
	}
	return models.ToDomainList(modelsList), nil
}

// =============== CRUD Operations ===============

func (r *userRepository) Create(u *user.User) error {
	m := models.ToUserModel(u)
	return r.db.Create(m).Error
}

func (r *userRepository) GetByID(id string) (*user.User, error) {
	ctx := context.Background()
	return r.findOneByField(ctx, "id", id)
}

func (r *userRepository) GetByEmail(email string) (*user.User, error) {
	ctx := context.Background()
	return r.findOneByField(ctx, "email", email)
}

func (r *userRepository) GetByUsername(username string) (*user.User, error) {
	ctx := context.Background()
	return r.findOneByField(ctx, "username", username)
}

func (r *userRepository) List(limit, offset int) ([]*user.User, error) {
	var modelsList []*models.UserModel
	if err := r.db.Limit(limit).Offset(offset).Find(&modelsList).Error; err != nil {
		return nil, err
	}
	return models.ToDomainList(modelsList), nil
}

func (r *userRepository) Count() (int64, error) {
	var count int64
	if err := r.db.Model(&models.UserModel{}).Count(&count).Error; err != nil {
		return 0, err
	}
	return count, nil
}

func (r *userRepository) Update(u *user.User) error {
	m := models.ToUserModel(u)
	return r.db.Save(m).Error
}

func (r *userRepository) UpdatePassword(userID, newPasswordHash string) error {
	return r.db.Model(&models.UserModel{}).
		Where("id = ?", userID).
		Update("password_hash", newPasswordHash).
		Error
}

func (r *userRepository) UpdateLastLogin(userID time.Time, lastLogin time.Time) error {
	return r.db.Model(&models.UserModel{}).
		Where("id = ?", userID).
		Update("last_login", lastLogin).
		Error
}

func (r *userRepository) SetVerified(userID string) error {
	return r.db.Model(&models.UserModel{}).
		Where("id = ?", userID).
		Update("is_verified", true).
		Error
}

func (r *userRepository) SetActive(userID string, isActive bool) error {
	return r.db.Model(&models.UserModel{}).
		Where("id = ?", userID).
		Update("is_active", isActive).
		Error
}

// =============== Delete Operations ===============

func (r *userRepository) Delete(id string) error {
	return r.db.Delete(&models.UserModel{}, "id = ?", id).Error
}

func (r *userRepository) SoftDelete(id string) error {
	return r.db.Delete(&models.UserModel{}, "id = ?", id).Error
}

// =============== Existence Check ===============

func (r *userRepository) ExistsByEmail(email string) (bool, error) {
	ctx := context.Background()
	return r.existsByField(ctx, "email", email)
}

func (r *userRepository) ExistsByUsername(username string) (bool, error) {
	ctx := context.Background()
	return r.existsByField(ctx, "username", username)
}

func (r *userRepository) ExistsByID(id string) (bool, error) {
	ctx := context.Background()
	return r.existsByField(ctx, "id", id)
}

// =============== Search & Filter ===============

func (r *userRepository) SearchByUsername(username string, limit, offset int) ([]*user.User, error) {
	ctx := context.Background()
	return r.searchByField(ctx, "username", username, limit, offset)
}

func (r *userRepository) SearchByEmail(query string, limit, offset int) ([]*user.User, error) {
	ctx := context.Background()
	return r.searchByField(ctx, "email", query, limit, offset)
}

func (r *userRepository) GetActiveUsers(limit, offset int) ([]*user.User, error) {
	var modelsList []*models.UserModel
	if err := r.db.Where("is_active = ?", true).
		Limit(limit).Offset(offset).Find(&modelsList).Error; err != nil {
		return nil, err
	}
	return models.ToDomainList(modelsList), nil
}

func (r *userRepository) GetVerifiedUsers(limit, offset int) ([]*user.User, error) {
	var modelsList []*models.UserModel
	if err := r.db.Where("is_verified = ?", true).
		Limit(limit).Offset(offset).Find(&modelsList).Error; err != nil {
		return nil, err
	}
	return models.ToDomainList(modelsList), nil
}

func (r *userRepository) GetUnverifiedUsers(limit, offset int) ([]*user.User, error) {
	var modelsList []*models.UserModel
	if err := r.db.Where("is_verified = ?", false).
		Limit(limit).Offset(offset).Find(&modelsList).Error; err != nil {
		return nil, err
	}
	return models.ToDomainList(modelsList), nil
}
