package report

import (
	"time"

	"github.com/DangBK1412/backend/core-backend/internal/models"
)

type ReportService interface {
	SaveMistake(mistake *models.MistakeLog) error
	GetTopicReport(topicID uint, classID uint) (*TopicReportResponse, error)
}

type Service struct {
	repo ReportRepository
}

func NewService(repository ReportRepository) *Service {
	return &Service{repo: repository}
}

func (s *Service) GetTopicReport(topicID uint, classID uint) (*TopicReportResponse, error) {
	var topicInfo struct {
		Name       string `gorm:"column:name"`
		GradeLevel uint   `gorm:"column:grade_level"`
	}

	err := s.repo.GetDB().Table("topics").
		Select("topic_name as name, grade_level").
		Where("id = ?", topicID).
		Scan(&topicInfo).Error

	if err != nil {
		return nil, err
	}

	summary, err := s.repo.GetTopicSummary(topicID, classID)
	if err != nil || summary == nil {
		summary = &ReportSummary{TotalStudents: 0, AverageMastery: 0}
	}

	mistakeStats, err := s.repo.GetMistakeStats(topicID, classID)
	if err != nil {
		mistakeStats = []MistakeStat{}
	}

	// Calculate % each mistake
	var totalMistakes int
	for _, ms := range mistakeStats {
		totalMistakes += ms.Count
	}
	for i := range mistakeStats {
		if totalMistakes > 0 {
			mistakeStats[i].Percentage = (float64(mistakeStats[i].Count) / float64(totalMistakes)) * 100
		}
	}

	if mistakeStats == nil {
		mistakeStats = []MistakeStat{}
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
