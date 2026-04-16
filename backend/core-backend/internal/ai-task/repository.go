package aitask

import (
	"github.com/DangBK1412/backend/core-backend/internal/models"
	"github.com/DangBK1412/backend/core-backend/internal/shared/repository"
	"gorm.io/gorm"
)

type Repository struct {
	db        *gorm.DB
	Questions *repository.BaseRepository[models.Question]
	AIConfigs *repository.BaseRepository[models.AIConfig]
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{
		db:        db,
		Questions: repository.NewBaseRepository[models.Question](db),
		AIConfigs: repository.NewBaseRepository[models.AIConfig](db),
	}
}

func (r *Repository) GetDB() *gorm.DB {
	return r.db
}

func (r *Repository) Create(q *models.Question) error {
	return r.Questions.Create(q)
}

func (r *Repository) GetByID(id uint) (*models.Question, error) {
	return r.Questions.GetByID(id)
}

func (r *Repository) GetByTopic(topicID uint, page, pageSize int) ([]models.Question, int64, error) {
	return r.Questions.GetWithScopes(page, pageSize, func(db *gorm.DB) *gorm.DB {
		return db.Where("topic_id = ?", topicID)
	})
}

func (r *Repository) GetConfig(studentID uint, classID *uint) (*models.AIConfig, error) {
	var config models.AIConfig
	db := r.db.Where("student_id = ?", studentID)
	if classID != nil {
		db = db.Where("class_id = ?", *classID)
	} else {
		db = db.Where("class_id IS NULL")
	}

	err := db.First(&config).Error
	if err != nil {
		return nil, err
	}
	return &config, nil
}

func (r *Repository) UpsertConfig(config *models.AIConfig) error {
	// Sử dụng tính năng OnConflict của GORM để tự động Update nếu trùng (student_id, class_id)
	return r.db.Save(config).Error
}
