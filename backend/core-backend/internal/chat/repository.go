package chat

import (
	"github.com/DangBK1412/backend/core-backend/internal/models"
	"github.com/DangBK1412/backend/core-backend/internal/shared/repository"

	"gorm.io/gorm"
)

type ChatRepository interface {
	SaveMessage(msg *models.Message) error
	GetSessionHistory(sessionID int) ([]models.Message, error)
	CreateSession(session *models.ChatSession) error
}

type Repository struct {
	db       *gorm.DB
	Messages *repository.BaseRepository[models.Message]
	Session  *repository.BaseRepository[models.ChatSession]
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{
		db:       db,
		Messages: repository.NewBaseRepository[models.Message](db),
		Session:  repository.NewBaseRepository[models.ChatSession](db),
	}
}

func (r *Repository) CreateSession(session *models.ChatSession) error {
	return r.Session.Create(session)
}

func (r *Repository) SaveMessage(msg *models.Message) error {
	return r.Messages.Create(msg)
}

func (r *Repository) GetSessionHistory(sessionID int) ([]models.Message, error) {
	// TODO: Query history message
	return nil, nil
}
