package auth

import (
	"github.com/DangBK1412/math-assistant-backend/core-backend/internal/models"
	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) CreateUser(user *models.User) (*models.User, error) {
	err := r.db.Create(user).Error
	return user, err
}

func (r *Repository) CreateUsers(users []models.User) error {
	return r.db.Create(&users).Error
}

func (r *Repository) GetUserByUsername(username string) (*models.User, error) {
	var user models.User
	err := r.db.Where("username = ?", username).First(&user).Error
	return &user, err
}

func (r *Repository) GetUserByID(userID uint) (*models.User, error) {
	var user models.User
	err := r.db.First(&user, userID).Error
	return &user, err
}

func (r *Repository) UpdateUser(user *models.User) error {
	return r.db.Save(user).Error
}

func (r *Repository) WithTransaction(fn func(txRepo *Repository) error) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		// create new repository with transaction
		txRepo := &Repository{db: tx}
		return fn(txRepo)
	})
}
