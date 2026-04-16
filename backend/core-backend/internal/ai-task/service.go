package aitask

import (
	"fmt"
	"log"

	"github.com/DangBK1412/backend/core-backend/internal/chat"
	"github.com/DangBK1412/backend/core-backend/internal/models"
	"github.com/DangBK1412/backend/core-backend/internal/report"
	"github.com/gocelery/gocelery"
)

type service struct {
	repo          *Repository
	celeryClient  *gocelery.CeleryClient
	reportService report.ReportService
	chatService   chat.ChatService
}

func NewService(
	repo *Repository,
	celeryClient *gocelery.CeleryClient,
	reportService report.ReportService,
	chatService chat.ChatService) AITasksService {
	return &service{
		repo:          repo,
		celeryClient:  celeryClient,
		reportService: reportService,
		chatService:   chatService,
	}
}

func (s *service) GetChatService() chat.ChatService {
	return s.chatService
}

func (s *service) GetReportService() report.ReportService {
	return s.reportService
}

func (s *service) RequestGenerate(topicID uint, difficulty string) error {
	taskName := "tasks.generate_math_question"

	_, err := s.celeryClient.Delay(taskName, topicID, difficulty)
	if err != nil {
		log.Printf("Failed to push task to Celery: %v", err)
		return err
	}

	log.Printf("Task %s queued for TopicID: %d", taskName, topicID)
	return nil
}

func (s *service) SaveGeneratedQuestion(q *models.Question) error {
	return s.repo.Create(q)
}

func (s *service) GetStudentConfig(studentID uint, classID *uint) (*models.AIConfig, error) {
	config, err := s.repo.GetConfig(studentID, classID)
	if err != nil {
		// Nếu không tìm thấy, trả về một bộ config mặc định (Bậc 3)
		return &models.AIConfig{
			StudentID:       studentID,
			ClassID:         classID,
			DetailLevel:     3,
			PromptFrequency: 3,
			DifficultyLevel: 2,
		}, nil
	}
	return config, nil
}

func (s *service) GetEffectiveConfig(studentID, classID uint) (*models.AIConfig, error) {
	var config models.AIConfig
	// Tìm cấu hình của Student trong lớp, nếu không có thì tìm cấu hình của lớp (student_id = 0)
	err := s.repo.GetDB().
		Where("(student_id = ? AND class_id = ?) OR (student_id = 0 AND class_id = ?)", studentID, classID, classID).
		Order("student_id DESC"). // StudentID cụ thể (ví dụ 15) sẽ lớn hơn 0, nên được xếp lên đầu
		First(&config).Error

	return &config, err
}

func (s *service) BuildSystemPrompt(config *models.AIConfig) string {
	if config == nil {
		return "Bạn là trợ lý học tập EduAI. Hãy giải bài tập chi tiết bằng LaTeX."
	}

	// Map Detail Level
	detailInstructions := map[int]string{
		1: "Trả lời cực kỳ ngắn gọn, chỉ đưa ra đáp án cuối cùng.",
		2: "Trả lời súc tích, lược bỏ các bước trung gian đơn giản.",
		3: "Giải chi tiết từng bước (step-by-step).",
		4: "Giải thích sâu về lý thuyết và các định lý liên quan.",
		5: "Phân tích học thuật chuyên sâu, đưa ra nhiều cách giải khác nhau.",
	}

	// Map Prompt Frequency (Tư duy gợi mở)
	interactionInstructions := map[int]string{
		1: "Cung cấp lời giải ngay lập tức.",
		3: "Vừa giải vừa đặt câu hỏi nhỏ để học sinh tự suy nghĩ.",
		5: "Sử dụng phương pháp Socrates: Tuyệt đối không cho đáp án, chỉ đặt câu hỏi gợi ý để học sinh tự tìm ra lời giải.",
	}

	prompt := fmt.Sprintf(
		"Bạn là trợ lý học tập EduAI. Phong cách của bạn: %s %s. Luôn sử dụng LaTeX cho công thức toán học.",
		detailInstructions[config.DetailLevel],
		interactionInstructions[config.PromptFrequency],
	)

	return prompt
}

func (s *service) MapDifficultyToTemp(level int) float64 {
    // Level càng cao (Olympic) có thể cần sáng tạo hơn, hoặc ngược lại tùy triết lý
    // Ở đây ví dụ: Level 1 (0.2 - ổn định), Level 5 (0.9 - sáng tạo/thử thách)
    return 0.1 + (float64(level) * 0.15)
}

func (s *service) UpdateClassConfig(teacherID uint, config *models.AIConfig) error {
	// 1. Kiểm tra xem ClassID có tồn tại và thuộc về giảng viên này không
	var class models.Class
	err := s.repo.GetDB().Where("id = ? AND teacher_id = ?", config.ClassID, teacherID).First(&class).Error
	if err != nil {
		return fmt.Errorf("bạn không có quyền cấu hình cho lớp học này hoặc lớp không tồn tại")
	}

	// 2. Ép StudentID về 0 hoặc một giá trị đặc biệt (ví dụ: 0)
	// để đánh dấu đây là cấu hình "Template" của lớp, không phải của riêng cá nhân nào.
	config.StudentID = 0

	return s.repo.UpsertConfig(config)
}
