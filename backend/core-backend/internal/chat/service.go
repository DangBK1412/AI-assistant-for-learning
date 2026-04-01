package chat

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/DangBK1412/backend/core-backend/configs"
	"github.com/DangBK1412/backend/core-backend/internal/models"
	"github.com/DangBK1412/backend/core-backend/internal/report"
	"github.com/DangBK1412/backend/core-backend/internal/storage"
	"gorm.io/datatypes"
)

type ChatService interface {
	ProcessMessageStream(sessionID, studentID, classID uint, content string, dataChan chan<- string) error
	// ProcessMessageMock(sessionID uint, studentID uint, classID uint, content string) (*models.Message, error)
	CreateNewChatSession(studentID uint, classID *uint, title string) (*models.ChatSession, error)
	ProcessImageUpload(dto UploadImageDTO) (map[string]interface{}, error)
	GetTokenCount(text string) int
	GetUserChatHistory(studentID uint, role string, page, pageSize int) ([]models.Message, int64, error)
	GetSessionsByStudent(studentID uint, page, pageSize int) ([]models.ChatSession, int64, error)
	GetChatHistory(sessionID uint, lastMessageID uint, pageSize int) ([]models.Message, error)
}

type Service struct {
	repo          ChatRepository
	reportService report.ReportService
	AIServiceURL  string
	HTTPClient    *http.Client
	aiConfig      *configs.AIConfig
	storage       storage.Storage
	InternalKey   string
}

func NewService(
	repo ChatRepository, reportService report.ReportService, aiURL string,
	aiConfig *configs.AIConfig, storage storage.Storage, internalKey string) *Service {
	return &Service{
		repo:          repo,
		reportService: reportService,
		AIServiceURL:  aiURL,
		HTTPClient: &http.Client{
			Timeout: time.Minute * 5,
		},
		aiConfig:    aiConfig,
		storage:     storage,
		InternalKey: internalKey,
	}
}

func (s *Service) CallPythonAIStream(prompt string, w io.Writer) error {
	reqBody := map[string]interface{}{
		"model":       "qwen2.5:3b",
		"messages":    []map[string]string{{"role": "user", "content": prompt}},
		"temperature": 0.7,
		"max_tokens":  1024,
		"stream":      true, // Bật stream cho Python
	}

	jsonData, _ := json.Marshal(reqBody)
	url := fmt.Sprintf("%s/v1/chat/completions", s.AIServiceURL)

	req, _ := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")
	if s.aiConfig != nil {
		req.Header.Set("X-Internal-Key", s.InternalKey)
	}

	resp, err := s.HTTPClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	reader := bufio.NewReader(resp.Body)
	for {
		line, err := reader.ReadBytes('\n')
		if err != nil {
			if err == io.EOF {
				break
			}
			return err
		}

		// Ghi trực tiếp dòng này xuống Response của Client (Frontend)
		w.Write(line)

		// Ép Go đẩy dữ liệu đi ngay (Flush)
		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}
	}
	return nil
}

func (s *Service) ProcessMessageMock(sessionID uint, studentID uint, classID uint, content string) (*models.Message, error) {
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

func (s *Service) ProcessMessageStream(sessionID, studentID, classID uint, content string, dataChan chan<- string) error {
	// 1. Lưu tin nhắn User vào DB (Vẫn làm đồng bộ trước khi stream)
	userMsg := &models.Message{
		SessionID:  sessionID,
		SenderRole: "user",
		Content:    content,
	}
	s.repo.SaveMessage(userMsg)

	// 2. Gọi Python AI với stream=true
	reqBody := map[string]interface{}{
		"model":       "qwen2.5:3b",
		"messages":    []map[string]string{{"role": "user", "content": content}},
		"stream":      true,
		"temperature": 0.7,
	}
	jsonData, _ := json.Marshal(reqBody)

	req, _ := http.NewRequestWithContext(
		context.Background(),
		"POST",
		s.AIServiceURL+"/v1/chat/completions",
		bytes.NewBuffer(jsonData),
	)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Internal-Key", s.InternalKey)

	resp, err := s.HTTPClient.Do(req)
	if err != nil {
		return fmt.Errorf("AI Service Do failed: %w", err)
	}
	defer resp.Body.Close()

	// 3. Đọc stream từ Python và đẩy vào channel
	reader := bufio.NewReader(resp.Body)
	var fullContent bytes.Buffer

	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			if err == io.EOF {
				break
			}
			return err
		}
		if line == "\n" || line == "" {
			continue
		}

		// Gửi nguyên dòng "data: {...}" về channel để Handler xử lý
		dataChan <- line

		// Lưu lại nội dung để cuối cùng lưu vào DB
		if strings.HasPrefix(line, "data: ") && !strings.Contains(line, "[DONE]") {
			var chunk struct {
				Content string `json:"content"`
			}
			json.Unmarshal([]byte(strings.TrimPrefix(line, "data: ")), &chunk)
			fullContent.WriteString(chunk.Content)
		}
	}

	// 4. Sau khi stream xong, lưu tin nhắn Assistant vào DB
	aiMsg := &models.Message{
		SessionID:  sessionID,
		SenderRole: "assistant",
		Content:    fullContent.String(),
	}
	return s.repo.SaveMessage(aiMsg)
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

func (s *Service) CreateNewChatSession(studentID uint, classID *uint, title string) (*models.ChatSession, error) {
	if title == "" {
		title = "New Chat Session - " + time.Now().Format("02/01 15:04")
	}

	// if s.repo == nil {
	// 	return nil, fmt.Errorf("ChatRepository is not initialized")
	// }

	cID := classID

	session := &models.ChatSession{
		StudentID:     studentID,
		ClassID:       cID,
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

func (s *Service) GetUserChatHistory(studentID uint, role string, page, pageSize int) ([]models.Message, int64, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}

	return s.repo.GetMessagesByUser(studentID, role, page, pageSize)
}

func (s *Service) GetSessionsByStudent(studentID uint, page, pageSize int) ([]models.ChatSession, int64, error) {
	return s.repo.GetUserSessions(studentID, page, pageSize)
}

func (s *Service) GetChatHistory(sessionID uint, lastMessageID uint, pageSize int) ([]models.Message, error) {
	if pageSize <= 0 {
		pageSize = 20
	}
	return s.repo.GetMessagesBySession(sessionID, lastMessageID, pageSize)
}
