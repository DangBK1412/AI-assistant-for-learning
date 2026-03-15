package chat

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/DangBK1412/backend/core-backend/internal/models"
	"github.com/DangBK1412/backend/core-backend/internal/report"
	"gorm.io/datatypes"
)

type ChatService interface {
	ProcessMessage(sessionID uint, studentID uint, classID uint, content string) (*models.Message, error)
}

type Service struct {
	repo          ChatRepository
	reportService report.ReportService
	AIServiceURL  string
	HTTPClient    *http.Client
}

func NewService(repo ChatRepository, aiURL string) *Service {
	return &Service{
		repo:         repo,
		AIServiceURL: aiURL,
		HTTPClient: &http.Client{
			Timeout: time.Second * 30,
		},
	}
}

func WaitForAIService(aiURL string, maxRetries int) error {
	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	for i := 1; i <= maxRetries; i++ {
		resp, err := client.Get(aiURL + "/health")
		if err == nil {
			defer resp.Body.Close()

			if resp.StatusCode == http.StatusOK {
				fmt.Println("AI service ready")
				return nil
			}
		}
		fmt.Printf("Waiting for AI service... (%d/%d)\n", i, maxRetries)
		time.Sleep(2 * time.Second)
	}
	return fmt.Errorf("AI service not available")
}

func (s *Service) ProcessMessage(sessionID uint, studentID uint, classID uint, content string) (*models.Message, error) {
	// 1. Lưu tin nhắn của học sinh
	userMsg := &models.Message{
		SessionID:  sessionID,
		SenderRole: "user",
		Content:    content,
	}
	s.repo.SaveMessage(userMsg)

	// 2. Gọi Mock LLM (Thay thế cho FastAPI call)
	aiResponse, analysis := s.mockAIAnalyzer(content)

	reasoningJSON, _ := json.Marshal(analysis.ReasoningSteps)

	// 3. Lưu tin nhắn phản hồi của AI
	aiMsg := &models.Message{
		SessionID:      sessionID,
		SenderRole:     "assistant",
		Content:        aiResponse,
		ReasoningSteps: datatypes.JSON(reasoningJSON), // GORM sẽ tự handle nếu field này là JSONB/string
	}
	err := s.repo.SaveMessage(aiMsg)

	if !analysis.IsCorrect { // Dùng IsCorrect đồng nhất với DTO
		mistake := &models.MistakeLog{
			StudentID:   studentID,
			ClassID:     classID,
			TopicID:     analysis.TopicID,
			MistakeType: analysis.ErrorCategory, // Dùng Category (Logic/Calculation) để dễ GROUP BY
			MessageID:   aiMsg.ID,
		}
		s.reportService.SaveMistake(mistake)
	}

	return aiMsg, err
}

// Hàm giả lập phản hồi từ AI (FastAPI/LLM)
// MOCK AI FUNCTION
func (s *Service) mockAIAnalyzer(input string) (string, report.AIAnalysisDTO) {
	return "Em hãy kiểm tra lại hằng đẳng thức nhé.", report.AIAnalysisDTO{
		TopicID:        101,
		IsCorrect:      false,
		DetectedErrors: []string{"Quên khai căn", "Nhầm dấu"}, // Khởi tạo slice đúng cách
		ErrorCategory:  "Logic",
		ReasoningSteps: []string{
			"B1: Nhận diện hằng đẳng thức a^2 - b^2",
			"B2: Kiểm tra bước biến đổi của học sinh",
			"B3: Phát hiện lỗi quên lấy căn bậc hai của 4",
		},
	}
}
