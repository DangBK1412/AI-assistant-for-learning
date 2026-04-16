package aitask

import (
	"github.com/DangBK1412/backend/core-backend/internal/chat"
	"github.com/DangBK1412/backend/core-backend/internal/models"
	"github.com/DangBK1412/backend/core-backend/internal/report"
	"gorm.io/gorm"
)

type QuestionRepository interface {
	Create(q *models.Question) error
	GetByID(id uint) (*models.Question, error)
	GetByTopic(topicID uint, page, pageSize int) ([]models.Question, int64, error)
	GetDB() *gorm.DB
}

type AIConfigRepository interface {
	GetConfig(studentID uint, classID *uint) (*models.AIConfig, error)
	UpsertConfig(config *models.AIConfig) error
	GetDB() *gorm.DB
}

type AITasksService interface {
	RequestGenerate(topicID uint, difficulty string) error
	SaveGeneratedQuestion(q *models.Question) error
	GetReportService() report.ReportService
	GetChatService() chat.ChatService
	GetStudentConfig(studentID uint, classID *uint) (*models.AIConfig, error)
	GetEffectiveConfig(studentID, classID uint) (*models.AIConfig, error)
	UpdateClassConfig(teacherID uint, config *models.AIConfig) error
	BuildSystemPrompt(config *models.AIConfig) string
	MapDifficultyToTemp(level int) float64
}
