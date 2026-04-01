package feedback

import (
	"errors"

	"github.com/DangBK1412/backend/core-backend/internal/models"
)

type FeedbackService interface {
	SubmitFeedback(fb *models.AIFeedback) error
	GetFeedback(id uint) (*models.AIFeedback, error)
	ReviewFeedback(id uint, reviewerID uint, status string, note string) error
	GetMessageFeedbacks(messageID uint) ([]models.AIFeedback, error)
	GetFeedbacks(page, pageSize int, status string) ([]models.AIFeedback, int64, error)
}

type Service struct {
	repo FeedbackRepository
}

func NewService(repo FeedbackRepository) *Service {
	return &Service{repo: repo}
}

func (s *Service) SubmitFeedback(fb *models.AIFeedback) error {
	if fb.MessageID == 0 {
		return errors.New("message_id is required")
	}
	// Mặc định status là pending khi mới tạo
	fb.ReviewStatus = "pending"
	return s.repo.Create(fb)
}

func (s *Service) GetFeedback(id uint) (*models.AIFeedback, error) {
	return s.repo.GetByID(id)
}

func (s *Service) ReviewFeedback(id uint, reviewerID uint, status string, note string) error {
	fb, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}

	fb.ReviewStatus = status
	fb.ReviewerNote = note
	fb.ReviewedBy = &reviewerID

	return s.repo.Update(fb)
}

func (s *Service) GetMessageFeedbacks(messageID uint) ([]models.AIFeedback, error) {
	return s.repo.ListByMessageID(messageID)
}

func (s *Service) GetFeedbacks(page, pageSize int, status string) ([]models.AIFeedback, int64, error) {
	// có thể thêm logic kiểm tra status hợp lệ ở đây (pending, reviewed...)
	return s.repo.ListFeedbacks(page, pageSize, status)
}
