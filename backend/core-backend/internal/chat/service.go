package chat

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/DangBK1412/backend/core-backend/configs"
	"github.com/DangBK1412/backend/core-backend/internal/models"
	"github.com/DangBK1412/backend/core-backend/internal/report"
	"github.com/DangBK1412/backend/core-backend/internal/storage"
	"gorm.io/datatypes"
)

type ChatService interface {
	ProcessMessage(sessionID uint, studentID uint, classID uint, content string) (*models.Message, error)
	CreateNewChatSession(studentID uint, classID uint, title string) (*models.ChatSession, error)
	ProcessImageUpload(dto UploadImageDTO) (map[string]interface{}, error)
	GetTokenCount(text string) int
}

type Service struct {
	repo          ChatRepository
	reportService report.ReportService
	AIServiceURL  string
	HTTPClient    *http.Client
	aiConfig      *configs.AIConfig
	storage       storage.Storage
}

func NewService(
	repo ChatRepository, reportService report.ReportService, aiURL string,
	aiConfig *configs.AIConfig, storage storage.Storage) *Service {
	return &Service{
		repo:          repo,
		reportService: reportService,
		AIServiceURL:  aiURL,
		HTTPClient: &http.Client{
			Timeout: time.Second * 30,
		},
		aiConfig: aiConfig,
		storage:  storage,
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

func (s *Service) GetTokenCount(text string) int {
	if s.aiConfig == nil || s.aiConfig.Tokenizer == nil {
		return 0
	}

	ids, _ := s.aiConfig.EncodeText(text)
	return len(ids)
}

func (s *Service) ProcessImageUpload(dto UploadImageDTO) (map[string]interface{}, error) {
	if dto.FileHeader.Size > 8<<20 {
		return nil, errors.New("file quá lớn (tối đa 8MB)")
	}

	// 2. Kiểm tra MimeType (Chỉ cho phép ảnh)
	buffer := make([]byte, 512)
	n, _ := dto.File.Read(buffer)
	mimeType := http.DetectContentType(buffer[:n])

	// Reset pointer để Storage có thể đọc lại từ đầu
	dto.File.Seek(0, io.SeekStart)

	allowedMime := map[string]bool{
		"image/jpeg": true,
		"image/png":  true,
		"image/webp": true,
	}
	if !allowedMime[mimeType] {
		return nil, errors.New("chỉ hỗ trợ định dạng ảnh (JPG, PNG, WEBP)")
	}

	// 3. Lưu vào Disk thông qua Storage Interface
	// filename tạo theo prefix timestamp để tránh trùng
	uniqueName := fmt.Sprintf("%d-%s", time.Now().Unix(), dto.FileHeader.Filename)
	path, err := s.storage.Save(dto.File, uniqueName)
	if err != nil {
		return nil, fmt.Errorf("không thể lưu file: %v", err)
	}

	mockAI := map[string]interface{}{
		"image_url":     path, // Storage sẽ trả về path như "/uploads/xxx.jpg"
		"detected_text": "Giải phương trình $x^2 - 5x + 6 = 0$",
		"solution":      "Phương trình có hai nghiệm: $x_1 = 2, x_2 = 3$",
		"steps": []map[string]interface{}{
			{"title": "Phân tích", "content": "Ta có $a=1, b=-5, c=6$"},
			{"title": "Tính Delta", "content": "$\\Delta = (-5)^2 - 4 \\cdot 1 \\cdot 6 = 1$"},
		},
	}

	return mockAI, nil
}
