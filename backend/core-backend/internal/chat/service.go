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
	CreateNewChatSession(studentID uint, classID uint, title string) (*models.ChatSession, error)
}

type Service struct {
	repo          ChatRepository
	reportService report.ReportService
	AIServiceURL  string
	HTTPClient    *http.Client
}

func NewService(repo ChatRepository, reportService report.ReportService, aiURL string) *Service {
	return &Service{
		repo:          repo,
		reportService: reportService,
		AIServiceURL:  aiURL,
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
		ReasoningSteps: datatypes.JSON(reasoningJSON),
	}
	err := s.repo.SaveMessage(aiMsg)

	if !analysis.IsCorrect {
		mistake := &models.MistakeLog{
			StudentID:   studentID,
			ClassID:     classID,
			TopicID:     analysis.TopicID,
			MistakeType: analysis.ErrorCategory,
			MessageID:   aiMsg.ID,
		}
		s.reportService.SaveMistake(mistake)
	}

	return aiMsg, err
}

// MOCK AI FUNCTION
func (s *Service) mockAIAnalyzer(input string) (string, report.AIAnalysisDTO) {
	return "Em hãy kiểm tra lại hằng đẳng thức nhé.", report.AIAnalysisDTO{
		TopicID:        101,
		IsCorrect:      false,
		DetectedErrors: []string{"Quên khai căn", "Nhầm dấu"},
		ErrorCategory:  "Logic",
		ReasoningSteps: []string{
			"B1: Nhận diện hằng đẳng thức a^2 - b^2",
			"B2: Kiểm tra bước biến đổi của học sinh",
			"B3: Phát hiện lỗi quên lấy căn bậc hai của 4",
		},
	}
}

func (s *Service) CreateNewChatSession(studentID uint, classID uint, title string) (*models.ChatSession, error) {
	if title == "" {
		title = "New Chat Session - " + time.Now().Format("02/01 15:04")
	}

	// if s.repo == nil {
	// 	return nil, fmt.Errorf("ChatRepository is not initialized")
	// }

	cID := classID

	session := &models.ChatSession{
		StudentID:     studentID,
		ClassID:       &cID,
		Title:         title,
		SessionStatus: "active",
	}

	err := s.repo.CreateSession(session)
	return session, err
}
