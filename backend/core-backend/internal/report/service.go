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
	GetStudentChart(studentID uint) (*StudentChartResponse, error)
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

func (s *Service) GetStudentChart(studentID uint) (*StudentChartResponse, error) {
	data, err := s.repo.GetStudentChartData(studentID)
	if err != nil {
		return nil, err
	}

	res := &StudentChartResponse{
		SevenDays:  []ProgressData{},
		OneMonth:   []ProgressData{},
		FiveMonths: []ProgressData{},
	}

	// Helper map để gom nhóm theo tháng
	monthMap := make(map[string][]float64)

	now := time.Now()
	sevenDaysAgo := now.AddDate(0, 0, -7)
	oneMonthAgo := now.AddDate(0, -1, 0)

	for _, p := range data {
		// 1. Xử lý 7 ngày (Hiển thị Thứ hoặc Ngày)
		if p.RecordedAt.After(sevenDaysAgo) {
			res.SevenDays = append(res.SevenDays, ProgressData{
				Name:  p.RecordedAt.Format("02/01"), // VD: 15/04
				Score: p.MasteryScore * 100,         // Convert 0.9 -> 90
			})
		}

		// 2. Xử lý 1 tháng (Gom theo tuần hoặc hiển thị ngày cách quãng)
		if p.RecordedAt.After(oneMonthAgo) {
			res.OneMonth = append(res.OneMonth, ProgressData{
				Name:  p.RecordedAt.Format("02/01"),
				Score: p.MasteryScore * 100,
			})
		}

		// 3. Xử lý 5 tháng (Gom nhóm và tính trung bình theo tháng)
		monthKey := p.RecordedAt.Format("Tháng 01")
		monthMap[monthKey] = append(monthMap[monthKey], p.MasteryScore*100)
	}

	// Chuyển monthMap thành slice cho FiveMonths
	for monthName, scores := range monthMap {
		var avg float64
		for _, s := range scores {
			avg += s
		}
		res.FiveMonths = append(res.FiveMonths, ProgressData{
			Name:  monthName,
			Score: avg / float64(len(scores)),
		})
	}

	return res, nil
}
