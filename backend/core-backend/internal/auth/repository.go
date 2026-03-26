package auth

import (
	"github.com/DangBK1412/backend/core-backend/internal/models"
	"github.com/DangBK1412/backend/core-backend/internal/shared/repository"
	"gorm.io/gorm"
)

type AuthRepository interface {
	GetUserByID(userID uint) (*models.User, error)
	GetUserByUsername(username string) (*models.User, error)
	CreateUser(user *models.User) (*models.User, error)
	CreateUsers(users []*models.User) error
	UpdateUser(user *models.User) error

	WithTransaction(fn func(tx *gorm.DB) error) error
	NewWithDB(tx *gorm.DB) *Repository

	GetUsersByRole(role string, page, pageSize int) ([]models.User, int64, error)
	ToggleUserStatus(userID uint, isActive bool) error
}

type Repository struct {
	db    *gorm.DB
	Users *repository.BaseRepository[models.User]
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{
		db:    db,
		Users: repository.NewBaseRepository[models.User](db),
	}
}

// delegation
func (r *Repository) NewWithDB(tx *gorm.DB) *Repository {
	return &Repository{
		Users: r.Users.NewWithDB(tx),
		db:    tx,
	}
}

func (r *Repository) CreateUser(user *models.User) (*models.User, error) {
	err := r.Users.Create(user)
	return user, err
}

func (r *Repository) CreateUsers(users []*models.User) error {
	return r.db.CreateInBatches(users, 100).Error
}

func (r *Repository) GetUserByUsername(username string) (*models.User, error) {
	var user models.User
	err := r.db.Where("username = ?", username).First(&user).Error

	if err != nil {
		return nil, err
	}

	return &user, err
}

func (r *Repository) GetUserByID(userID uint) (*models.User, error) {
	return r.Users.GetByID(userID)
}

func (r *Repository) UpdateUser(user *models.User) error {
	return r.Users.Update(user)
}

func (r *Repository) WithTransaction(fn func(tx *gorm.DB) error) error {
	return r.Users.WithTransaction(fn)
}

func FilterByRole(role string) func(db *gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		if role != "" {
			return db.Where("role = ?", role)
		}
		return db
	}
}

func (r *Repository) GetUsersByRole(role string, page, pageSize int) ([]models.User, int64, error) {
	return r.Users.GetWithScopes(page, pageSize, FilterByRole(role))
}

func (r *Repository) ToggleUserStatus(userID uint, isActive bool) error {
    return r.db.Model(&models.User{}).
        Where("id = ?", userID).
        Update("is_active", isActive).Error
}
