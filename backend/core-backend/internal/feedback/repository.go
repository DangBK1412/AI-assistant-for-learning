package feedback

import (
	"github.com/DangBK1412/backend/core-backend/internal/models"
	"github.com/DangBK1412/backend/core-backend/internal/shared/repository"
	"gorm.io/gorm"
)

type FeedbackRepository interface {
	Create(fb *models.AIFeedback) error
	GetByID(id uint) (*models.AIFeedback, error)
	Update(fb *models.AIFeedback) error
	Delete(id uint) error
	ListByMessageID(messageID uint) ([]models.AIFeedback, error)
	ListFeedbacks(page, pageSize int, status string) ([]models.AIFeedback, int64, error)
}

type Repository struct {
	db       *gorm.DB
	baseRepo *repository.BaseRepository[models.AIFeedback]
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{
		db:       db,
		baseRepo: repository.NewBaseRepository[models.AIFeedback](db),
	}
}

func (r *Repository) Create(fb *models.AIFeedback) error {
	return r.baseRepo.Create(fb)
}

func (r *Repository) GetByID(id uint) (*models.AIFeedback, error) {
	// Sử dụng db trực tiếp để Preload thông tin Message hoặc User nếu cần
	var fb models.AIFeedback
	err := r.db.Preload("Message").Preload("User").First(&fb, id).Error
	return &fb, err
}

func (r *Repository) Update(fb *models.AIFeedback) error {
	return r.baseRepo.Update(fb)
}

func (r *Repository) Delete(id uint) error {
	return r.baseRepo.Delete(id)
}

func (r *Repository) ListByMessageID(messageID uint) ([]models.AIFeedback, error) {
	var feedbacks []models.AIFeedback
	err := r.db.Where("message_id = ?", messageID).Find(&feedbacks).Error
	return feedbacks, err
}

func (r *Repository) ListFeedbacks(page, pageSize int, status string) ([]models.AIFeedback, int64, error) {
	var scopes []func(*gorm.DB) *gorm.DB

	// Thêm scope lọc theo status nếu có truyền vào
	if status != "" {
		scopes = append(scopes, func(db *gorm.DB) *gorm.DB {
			return db.Where("review_status = ?", status)
		})
	}

	// Thêm scope để luôn load kèm Message và User để Admin dễ theo dõi
	scopes = append(scopes, func(db *gorm.DB) *gorm.DB {
		return db.Preload("Message").Preload("User")
	})

	// Sử dụng GetWithScopes của BaseRepository
	return r.baseRepo.GetWithScopes(page, pageSize, scopes...)
}
