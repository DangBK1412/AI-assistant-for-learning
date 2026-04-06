package aitask

import (
	"github.com/DangBK1412/backend/core-backend/internal/chat"
	"github.com/DangBK1412/backend/core-backend/internal/models"
	"github.com/DangBK1412/backend/core-backend/internal/report"
)

type QuestionRepository interface {
	Create(q *models.Question) error
	GetByID(id uint) (*models.Question, error)
	GetByTopic(topicID uint, page, pageSize int) ([]models.Question, int64, error)
}

type AITasksService interface {
	RequestGenerate(topicID uint, difficulty string) error
	SaveGeneratedQuestion(q *models.Question) error
	GetReportService() report.ReportService
	GetChatService() chat.ChatService
}
