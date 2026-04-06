package aitask

import (
	"github.com/DangBK1412/backend/core-backend/internal/models"
	"github.com/DangBK1412/backend/core-backend/internal/shared/repository"
	"gorm.io/gorm"
)

type Repository struct {
	db        *gorm.DB
	Questions *repository.BaseRepository[models.Question]
}

func NewRepository(db *gorm.DB) QuestionRepository {
	return &Repository{
		db:        db,
		Questions: repository.NewBaseRepository[models.Question](db),
	}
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