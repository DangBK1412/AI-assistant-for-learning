package chat

import (
	"github.com/DangBK1412/backend/core-backend/internal/models"
	"github.com/DangBK1412/backend/core-backend/internal/shared/repository"

	"gorm.io/gorm"
)

type ChatRepository interface {
	SaveMessage(msg *models.Message) error
	GetSessionHistory(sessionID int) ([]models.Message, error)
}

type Repository struct {
	db       *gorm.DB
	Messages *repository.BaseRepository[models.Message]
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{
		db:       db,
		Messages: repository.NewBaseRepository[models.Message](db),
	}
}

func (r *Repository) SaveMessage(msg *models.Message) error {
	result := r.db.Create(msg)
    return result.Error
}

func (r *Repository) GetSessionHistory(sessionID int) ([]models.Message, error) {
	// TODO: Query history message
	return nil, nil
}
