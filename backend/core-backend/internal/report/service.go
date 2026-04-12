package report

import (
	"strconv"
	"time"

	"github.com/DangBK1412/backend/core-backend/internal/models"
)

type ReportService interface {
	SaveMistake(mistake *models.MistakeLog) error
	GetTopicReport(topicID uint, classID uint) (*TopicReportResponse, error)
	GetTopHardestTopics(classID *uint, gradeLevel *uint) ([]HardestTopicResponse, error)
	GetTopicContext(idStr string) (map[string]interface{}, error)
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

	studentProgressList, err := s.GetStudentProgressList(&classID, &topicID)
	if err != nil {
		studentProgressList = []StudentShortInfo{}
	}

	return &TopicReportResponse{
		TopicID:         topicID,
		TopicName:       topicInfo.Name,
		GradeLevel:      topicInfo.GradeLevel,
		Summary:         *summary,
		MistakeAnalysis: mistakeStats,
		StudentProgress: studentProgressList,
		UpdatedAt:       time.Now(),
	}, nil
}

func (s *Service) SaveMistake(mistake *models.MistakeLog) error {
	return s.repo.SaveMistake(mistake)
}

func (s *Service) GetStudentProgressList(classID *uint, topicID *uint) ([]StudentShortInfo, error) {
	progressList, err := s.repo.GetStudentProgressList(classID, topicID)
	if err != nil {
		return nil, err
	}

	studentInfos := make([]StudentShortInfo, 0, len(progressList))

	// 3. Mapping data and calculate mastery
	for _, p := range progressList {
		status := "Average"
		if p.MasteryScore >= 80 {
			status = "Excellent"
		} else if p.MasteryScore < 50 {
			status = "Struggling"
		}

		info := StudentShortInfo{
			StudentID:    int(p.StudentID),
			FullName:     p.Student.FullName,
			MasteryScore: p.MasteryScore,
			Status:       status,
		}
		studentInfos = append(studentInfos, info)
	}

	return studentInfos, nil
}

func (s *Service) GetTopHardestTopics(classID *uint, gradeLevel *uint) ([]HardestTopicResponse, error) {
	return s.repo.GetHardestTopics(classID, gradeLevel, 10)
}

func (s *Service) GetTopicContext(idStr string) (map[string]interface{}, error) {
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil || id == 0 { // Chặn ngay nếu ID = 0
		return map[string]interface{}{
			"topic_id":     1,
			"name":         "Chủ đề tổng hợp",
			"grade":        6,
			"instructions": "Học sinh chưa chọn chủ đề cụ thể. Hãy tạo một bài tập toán lớp 6 ngẫu nhiên.",
		}, nil
		// Thay vì return err (gây 404), ta trả về một context "vạn năng" để AI vẫn chạy được.
	}

	topic, err := s.repo.GetTopicByID(uint(id))
	if err != nil {
		return nil, err
	}

	// Trả về format mà Python AI Service đang mong đợi
	return map[string]interface{}{
		"topic_id":     topic.ID,
		"name":         topic.TopicName,
		"grade":        topic.GradeLevel,
		"instructions": "Sử dụng dấu $ cho công thức LaTeX trong dòng và $$ cho khối. Trả về kết quả dưới dạng JSON có trường content và solution.",
	}, nil
}
