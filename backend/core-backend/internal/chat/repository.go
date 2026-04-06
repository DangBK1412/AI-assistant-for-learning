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
		Order("created_at ASC"). // Tin nhắn trong session thì nên để cũ -> mới
		Find(&messages).Error
	return messages, err
}

func (r *Repository) GetMessagesByUser(studentID uint, role string, page, pageSize int) ([]models.Message, int64, error) {
	var messages []models.Message
	var total int64

	// Khởi tạo query: Join với bảng chat_sessions để lọc theo StudentID
	query := r.db.Model(&models.Message{}).
		Joins("JOIN chat_sessions ON chat_sessions.id = messages.session_id").
		Where("chat_sessions.student_id = ?", studentID)

	// Lọc theo người gửi (user/assistant) nếu có yêu cầu
	if role != "" {
		query = query.Where("messages.sender_role = ?", role)
	}

	// Đếm tổng số bản ghi trước khi phân trang
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Thực hiện phân trang và sắp xếp mới nhất lên đầu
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

	// Đếm tổng số session để phân trang
	query.Count(&total)

	// Lấy session mới nhất lên đầu
	err := query.Order("updated_at DESC").
		Limit(pageSize).
		Offset((page - 1) * pageSize).
		Find(&sessions).Error

	return sessions, total, err
}

func (r *Repository) GetMessagesBySession(sessionID uint, lastMessageID uint, pageSize int) ([]models.Message, error) {
	var messages []models.Message

	query := r.db.Where("session_id = ?", sessionID)

	// Logic "Kéo lên trên hiện tin nhắn cũ":
	// Lấy các tin nhắn có ID nhỏ hơn ID của tin nhắn cũ nhất đang hiển thị
	if lastMessageID > 0 {
		query = query.Where("id < ?", lastMessageID)
	}

	// Lấy pageSize tin nhắn, sắp xếp giảm dần để lấy cái gần nhất trước
	err := query.Order("id DESC").
		Limit(pageSize).
		Find(&messages).Error

	// Sau đó ở Service hoặc Frontend, bạn có thể đảo ngược lại mảng
	// để tin nhắn mới nằm ở dưới cùng theo đúng UI.
	return messages, err
}

func (r *Repository) WithTransaction(fn func(txRepo ChatRepository) error) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		return fn(NewRepository(tx)) // NewRepository returns *Repository which implements the interface
	})
}

func (r *Repository) Create(value interface{}) error {
	return r.db.Create(value).Error
}

func (r *Repository) GetLastMessages(sessionID uint, limit int) ([]models.Message, error) {
	var messages []models.Message
	// Lấy N tin nhắn mới nhất, sắp xếp ID giảm dần
	err := r.db.Where("session_id = ?", sessionID).
		Order("id DESC").
		Limit(limit).
		Find(&messages).Error

	if err != nil {
		return nil, err
	}

	// Đảo ngược lại mảng để đúng thứ tự thời gian (cũ -> mới) cho AI dễ đọc
	for i, j := 0, len(messages)-1; i < j; i, j = i+1, j-1 {
		messages[i], messages[j] = messages[j], messages[i]
	}

	return messages, nil
}

func (r *Repository) GetSessionByID(id uint) (*models.ChatSession, error) {
	var session models.ChatSession
	// Sử dụng r.db (là thực thể gorm nội bộ của Repo)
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
