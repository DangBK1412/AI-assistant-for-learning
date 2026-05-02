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

func (s *service) RequestGenerate(topicID uint, difficulty string, classID uint) error {
	taskName := "tasks.generate_math_question"

	// Lấy config cho lớp
	config, _ := s.GetEffectiveConfig(classID)
	detailLevel := 3
	promptFrequency := 3
	if config != nil {
		detailLevel = config.DetailLevel
		promptFrequency = config.PromptFrequency
		// Nếu difficulty chưa được chỉ định rõ, map từ config
		if difficulty == "" {
			difficulty = mapDifficultyLevel(config.DifficultyLevel)
		}
	}

	_, err := s.celeryClient.Delay(taskName, topicID, difficulty, 0, "", detailLevel, promptFrequency)
	if err != nil {
		log.Printf("Failed to push task to Celery: %v", err)
		return err
	}

	log.Printf("Task %s queued for TopicID: %d, detail=%d, freq=%d", taskName, topicID, detailLevel, promptFrequency)
	return nil
}

func mapDifficultyLevel(level int) string {
	switch level {
	case 1, 2:
		return "easy"
	case 4, 5:
		return "hard"
	default:
		return "medium"
	}
}

func (s *service) SaveGeneratedQuestion(q *models.Question) error {
	return s.repo.Create(q)
}

func (s *service) GetEffectiveConfig(classID uint) (*models.AIConfig, error) {
	var config models.AIConfig
	err := s.repo.GetDB().Where("class_id = ?", classID).First(&config).Error

	if err != nil {
		return &models.AIConfig{
			ClassID:         &classID,
			DetailLevel:     3,
			PromptFrequency: 3,
			DifficultyLevel: 3,
		}, nil
	}

	return &config, nil
}

func (s *service) BuildSystemPrompt(config *models.AIConfig) string {
	detailInstruction := getDetailInstruction(config.DetailLevel)
	interactionInstruction := getInteractionInstruction(config.PromptFrequency)
	difficultyText := mapDifficultyLevel(config.DifficultyLevel)

	fewShot := ""
	switch config.PromptFrequency {
	case 5:
		fewShot = `

VÍ DỤ BẮT BUỘC LÀM THEO:
User: Tính 2 + 3 bằng bao nhiêu?
Assistant: Em đã thử tính chưa? Em nghĩ bước đầu tiên nên làm gì?

User: Đáp án là 5 phải không?
Assistant: Em dựa vào cách nào để ra 5? Em có thể giải thích không?

VÍ DỤ TUYỆT ĐỐI KHÔNG LÀM:
User: Tính 2 + 3?
Assistant: 2 + 3 = 5.`

	case 4:
		fewShot = `

VÍ DỤ BẮT BUỘC LÀM THEO:
User: Tính 2 + 3?
Assistant: Em hãy thử cộng từng số. Bắt đầu từ 2, thêm 3 đơn vị thì được bao nhiêu?`
	}

	return fmt.Sprintf(
		`Bạn là trợ lý học tập EduAI cho học sinh THCS Việt Nam.

NGÔN NGỮ: CHỈ dùng Tiếng Việt.

PHONG CÁCH GIẢNG DẠY:
- Mức độ chi tiết: %s
- Phương pháp tương tác: %s
- Độ khó: %s
%s`,
		detailInstruction,
		interactionInstruction,
		difficultyText,
		fewShot,
	)
}

// getDetailInstruction trả về hướng dẫn cho mọi level 1-5,
// dùng switch thay map để không bao giờ trả về chuỗi rỗng.
func getDetailInstruction(level int) string {
	switch level {
	case 1:
		return "Trả lời cực kỳ ngắn gọn, chỉ đưa ra đáp án cuối cùng, không giải thích."
	case 2:
		return "Trả lời súc tích, lược bỏ các bước trung gian đơn giản."
	case 3:
		return "Giải chi tiết từng bước (step-by-step)."
	case 4:
		return "Giải thích sâu về lý thuyết và các định lý liên quan đến bài toán."
	case 5:
		return "Phân tích học thuật chuyên sâu, đưa ra nhiều cách giải khác nhau nếu có thể."
	default:
		return "Giải chi tiết từng bước (step-by-step)."
	}
}

// getInteractionInstruction trả về hướng dẫn cho mọi level 1-5.
func getInteractionInstruction(level int) string {
	switch level {
	case 1:
		return "Cung cấp lời giải đầy đủ và đáp án ngay lập tức."
	case 2:
		return "Đưa ra lời giải kèm một câu hỏi nhỏ để kiểm tra hiểu bài."
	case 3:
		return "Vừa giải vừa đặt câu hỏi gợi mở để học sinh tự suy nghĩ từng bước."
	case 4:
		return "Chỉ gợi ý hướng giải quyết, để học sinh tự tìm bước tiếp theo. Không đưa đáp án trừ khi học sinh yêu cầu rõ ràng."
	case 5:
		return `Áp dụng phương pháp Socrates hoàn toàn: TUYỆT ĐỐI KHÔNG đưa ra lời giải hay đáp án dưới bất kỳ hình thức nào. Chỉ được phép đặt câu hỏi gợi ý để học sinh tự tìm ra. Nếu học sinh yêu cầu đáp án, hãy tiếp tục hỏi ngược lại thay vì trả lời thẳng.`
	default:
		return "Vừa giải vừa đặt câu hỏi gợi mở để học sinh tự suy nghĩ từng bước."
	}
}

func (s *service) MapDifficultyToTemp(level int) float64 {
	return 0.1 + (float64(level) * 0.15)
}

func (s *service) UpdateClassConfig(teacherID uint, config *models.AIConfig) error {
	var class models.Class
	err := s.repo.GetDB().Where("id = ? AND teacher_id = ?", config.ClassID, teacherID).First(&class).Error
	if err != nil {
		return fmt.Errorf("bạn không có quyền cấu hình cho lớp học này hoặc lớp không tồn tại")
	}

	return s.repo.UpsertConfig(config)
}
