package report

import (
	"time"

	"github.com/DangBK1412/backend/core-backend/internal/models"
	"github.com/DangBK1412/backend/core-backend/internal/storage"
)

type ReportService interface {
	SaveMistake(mistake *models.MistakeLog) error
	GetTopicReport(topicID uint, classID uint) (*TopicReportResponse, error)
}

type Service struct {
	storage storage.Storage
	repo    ReportRepository
}

func NewService(storage storage.Storage, repository ReportRepository) *Service {
	return &Service{storage: storage, repo: repository}
}

func (s *Service) GetTopicReport(topicID uint, classID uint) (*TopicReportResponse, error) {
	// 1. Lấy thông tin cơ bản về Topic (Tên, khối lớp) từ bảng topics
	var topicInfo struct {
		Name       string
		GradeLevel uint
	}
	if err := s.repo.GetDB().Table("topics").Select("topic_name, grade_level").Where("id = ?", topicID).Scan(&topicInfo).Error; err != nil {
		return nil, err
	}

	// 2. Lấy các chỉ số tổng hợp
	summary, err := s.repo.GetTopicSummary(topicID, classID)
	if err != nil {
		return nil, err
	}

	// 3. Lấy phân tích lỗi sai (MistakeStat)
	mistakeStats, err := s.repo.GetMistakeStats(topicID, classID)
	if err != nil {
		return nil, err
	}

	// Tính % cho từng loại lỗi
	var totalMistakes int
	for _, s := range mistakeStats {
		totalMistakes += s.Count
	}
	for i := range mistakeStats {
		if totalMistakes > 0 {
			mistakeStats[i].Percentage = (float64(mistakeStats[i].Count) / float64(totalMistakes)) * 100
		}
	}

	return &TopicReportResponse{
		TopicID:         topicID,
		TopicName:       topicInfo.Name,
		GradeLevel:      topicInfo.GradeLevel,
		Summary:         *summary,
		MistakeAnalysis: mistakeStats,
		UpdatedAt:       time.Now(),
	}, nil
}

func (s *Service) SaveMistake(mistake *models.MistakeLog) error {
	return s.repo.SaveMistake(mistake)
}
