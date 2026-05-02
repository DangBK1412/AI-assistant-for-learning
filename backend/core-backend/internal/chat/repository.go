package chat

import (
	"log"

	"github.com/DangBK1412/backend/core-backend/internal/models"
	"github.com/DangBK1412/backend/core-backend/internal/shared/repository"

	"gorm.io/gorm"
)

type ChatRepository interface {
	SaveMessage(msg *models.Message) error
	GetSessionHistory(sessionID int) ([]models.Message, error)
	CreateSession(session *models.ChatSession) error
	GetMessagesByUser(studentID uint, role string, page, pageSize int) ([]models.Message, int64, error)
	GetUserSessions(studentID uint, page, pageSize int) ([]models.ChatSession, int64, error)
	GetMessagesBySession(sessionID uint, lastMessageID uint, pageSize int) ([]models.Message, error)
	WithTransaction(fn func(txRepo ChatRepository) error) error
	GetLastMessages(sessionID uint, limit int) ([]models.Message, error)
	GetSessionByID(id uint) (*models.ChatSession, error)
	GetTopicIDBySession(sessionID uint) uint
	Create(value interface{}) error
	GetTopicsByGrade(grade uint) ([]models.Topic, error)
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
	var messages []models.Message
	err := r.db.Where("session_id = ?", sessionID).
		Order("created_at ASC").
		Find(&messages).Error
	return messages, err
}

func (r *Repository) GetMessagesByUser(studentID uint, role string, page, pageSize int) ([]models.Message, int64, error) {
	var messages []models.Message
	var total int64

	query := r.db.Model(&models.Message{}).
		Joins("JOIN chat_sessions ON chat_sessions.id = messages.session_id").
		Where("chat_sessions.student_id = ?", studentID)

	if role != "" {
		query = query.Where("messages.sender_role = ?", role)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	err := query.Order("messages.created_at DESC").
		Limit(pageSize).
		Offset(offset).
		Find(&messages).Error

	return messages, total, err
}

func (r *Repository) GetUserSessions(studentID uint, page, pageSize int) ([]models.ChatSession, int64, error) {
	var sessions []models.ChatSession
	var total int64

	query := r.db.Model(&models.ChatSession{}).Where("student_id = ?", studentID)

	query.Count(&total)

	err := query.Order("updated_at DESC").
		Limit(pageSize).
		Offset((page - 1) * pageSize).
		Find(&sessions).Error

	return sessions, total, err
}

func (r *Repository) GetMessagesBySession(sessionID uint, lastMessageID uint, pageSize int) ([]models.Message, error) {
	var messages []models.Message

	query := r.db.Where("session_id = ? AND sender_role IN ('user', 'assistant')", sessionID)

	if lastMessageID > 0 {
		query = query.Where("id < ?", lastMessageID)
	}

	err := query.Order("id DESC").
		Limit(pageSize).
		Find(&messages).Error

	return messages, err
}

func (r *Repository) WithTransaction(fn func(txRepo ChatRepository) error) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		return fn(NewRepository(tx))
	})
}

func (r *Repository) Create(value interface{}) error {
	return r.db.Create(value).Error
}

func (r *Repository) GetLastMessages(sessionID uint, limit int) ([]models.Message, error) {
	var messages []models.Message
	err := r.db.Where("session_id = ? AND sender_role IN ('user', 'assistant')", sessionID).
		Order("id DESC").
		Limit(limit).
		Find(&messages).Error

	if err != nil {
		return nil, err
	}

	for i, j := 0, len(messages)-1; i < j; i, j = i+1, j-1 {
		messages[i], messages[j] = messages[j], messages[i]
	}

	return messages, nil
}

func (r *Repository) GetSessionByID(id uint) (*models.ChatSession, error) {
	var session models.ChatSession
	err := r.db.First(&session, id).Error
	return &session, err
}

func (r *Repository) GetTopicIDBySession(sessionID uint) uint {
	var debugInfo struct {
		TopicID uint
		ClassID *uint
		Grade   *int
	}

	r.db.Table("chat_sessions").
		Select("chat_sessions.class_id, classes.grade_level, topics.id as topic_id").
		Joins("LEFT JOIN classes ON classes.id = chat_sessions.class_id").
		Joins("LEFT JOIN topics ON topics.grade_level = classes.grade_level").
		Where("chat_sessions.id = ?", sessionID).
		Limit(1).
		Scan(&debugInfo)

	if debugInfo.TopicID == 0 {
		log.Printf("[DB ERROR] Session %d không tìm thấy Topic. ClassID: %v, Grade: %v",
			sessionID, debugInfo.ClassID, debugInfo.Grade)
	}

	return debugInfo.TopicID
}

func (r *Repository) GetTopicsByGrade(grade uint) ([]models.Topic, error) {
	var topics []models.Topic
	err := r.db.Where("grade_level = ?", grade).Find(&topics).Error
	return topics, err
}
