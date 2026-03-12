package auth

import (
	"github.com/DangBK1412/math-assistant-backend/core-backend/internal/models"
	"github.com/DangBK1412/math-assistant-backend/core-backend/internal/shared/repository"
	"gorm.io/gorm"
)

// use for unit test
type AuthRepository interface {
    CreateUser(user *models.User) (*models.User, error)
    CreateUsers(users []models.User) error
    GetUserByUsername(username string) (*models.User, error)
    GetUserByID(userID uint) (*models.User, error)
    UpdateUser(user *models.User) error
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

func (r *Repository) CreateUser(user *models.User) (*models.User, error) {
	err := r.Users.Create(user)
	return user, err
}

func (r *Repository) CreateUsers(users []models.User) error {
	// gorm auto detect bulk insert if using slice
	return r.db.Create(&users).Error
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

// func (r *Repository) WithTransaction(fn func(txRepo *Repository) error) error {
// 	return r.db.Transaction(func(tx *gorm.DB) error {
// 		// create new repository with transaction
// 		txRepo := &Repository{db: tx}
// 		return fn(txRepo)
// 	})
// }
