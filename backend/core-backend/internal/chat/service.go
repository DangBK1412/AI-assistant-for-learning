package chat

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/DangBK1412/backend/core-backend/configs"
	"github.com/DangBK1412/backend/core-backend/internal/models"
	"github.com/DangBK1412/backend/core-backend/internal/report"
	"github.com/DangBK1412/backend/core-backend/internal/storage"
	"github.com/gocelery/gocelery"
	"github.com/gomodule/redigo/redis"
)

var milestoneRe = regexp.MustCompile(`(?i)(x\s*=|đáp án|kết quả|bằng|(?:\d+[\+\-\*\/])+\d+\s*=)`)

type ChatService interface {
	ProcessMessageStream(sessionID, studentID, classID uint, content string, dataChan chan<- string, isGenMode bool) error
	// ProcessMessageMock(sessionID uint, studentID uint, classID uint, content string) (*models.Message, error)
	CreateNewChatSession(studentID uint, classID *uint, title string) (*models.ChatSession, error)
	ProcessImageUpload(dto UploadImageDTO) (map[string]interface{}, error)
	GetTokenCount(text string) int
	GetUserChatHistory(studentID uint, role string, page, pageSize int) ([]models.Message, int64, error)
	GetSessionsByStudent(studentID uint, page, pageSize int) ([]models.ChatSession, int64, error)
	GetChatHistory(sessionID uint, lastMessageID uint, pageSize int) ([]models.Message, error)

	PushGenQuestionTask(topicID uint, difficulty string, sessionID uint, userContent string) error

	ProcessMessageWithDetection(sessionID uint, studentID uint, content string, dataChan chan string, isGenMode bool)
	HandleUserMessage(repo ChatRepository, session *models.ChatSession, msg *models.Message) error
	GetTopicIDBySession(sessionID uint) uint

	SaveMessage(msg *models.Message) error
	GetHub() *QuestionHub
	GetRedisPool() *redis.Pool
	GetRepo() ChatRepository
}

type Service struct {
	repo          ChatRepository
	reportService report.ReportService
	AIServiceURL  string
	HTTPClient    *http.Client
	aiConfig      *configs.AIConfig
	storage       storage.Storage
	InternalKey   string
	celeryClient  *gocelery.CeleryClient
	redisPool     *redis.Pool
	hub           *QuestionHub
}

func NewService(
	repo ChatRepository, reportService report.ReportService, aiURL string,
	aiConfig *configs.AIConfig, storage storage.Storage, internalKey string,
	celeryClient *gocelery.CeleryClient, redisPool *redis.Pool, hub *QuestionHub) *Service {
	return &Service{
		repo:          repo,
		reportService: reportService,
		AIServiceURL:  aiURL,
		HTTPClient: &http.Client{
			Timeout: time.Minute * 5,
		},
		aiConfig:     aiConfig,
		storage:      storage,
		InternalKey:  internalKey,
		celeryClient: celeryClient,
		redisPool:    redisPool,
		hub:          hub,
	}
}

func (s *Service) GetHub() *QuestionHub {
	return s.hub
}

func (s *Service) GetRedisPool() *redis.Pool {
	return s.redisPool
}

func (s *Service) GetRepo() ChatRepository {
	return s.repo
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

func (s *Service) GetTopicIDBySession(sessionID uint) uint {
	return s.repo.GetTopicIDBySession(sessionID)
}

func (s *Service) ProcessMessageStream(sessionID, studentID, classID uint, content string, dataChan chan<- string, isGenMode bool) error {
	return s.repo.WithTransaction(func(txRepo ChatRepository) error {

		userMsg := &models.Message{
			SessionID:  sessionID,
			SenderRole: "user",
			Content:    content,
		}

		session := &models.ChatSession{
			ID:        sessionID,
			StudentID: studentID,
			ClassID:   &classID,
		}

		const windowSize = 10
		history, err := txRepo.(*Repository).GetLastMessages(sessionID, windowSize)
		if err != nil {
			log.Printf("Lỗi lấy context history: %v", err)
		}

		aiMessages := []map[string]string{
			{
				"role":    "system",
				"content": "Bạn là trợ lý học tập EduAI. Hãy giải bài tập toán một cách chi tiết, sử dụng LaTeX cho các công thức. Dựa vào lịch sử trò chuyện để trả lời mạch lạc.",
			},
		}

		for _, m := range history {
			aiMessages = append(aiMessages, map[string]string{
				"role":    m.SenderRole,
				"content": m.Content,
			})
		}

		aiMessages = append(aiMessages, map[string]string{
			"role":    "user",
			"content": content,
		})

		reqBody := map[string]interface{}{
			"model":       "qwen2.5:3b",
			"messages":    aiMessages,
			"stream":      true,
			"temperature": 0.7,
		}
		jsonData, _ := json.Marshal(reqBody)

		req, err := http.NewRequestWithContext(
			context.Background(),
			"POST",
			s.AIServiceURL+"/v1/chat/completions",
			bytes.NewBuffer(jsonData),
		)
		if err != nil {
			return fmt.Errorf("failed to create request: %w", err)
		}

		req.Header.Set("Content-Type", "application/json")
		if s.InternalKey != "" {
			req.Header.Set("X-Internal-Key", s.InternalKey)
		}

		resp, err := s.HTTPClient.Do(req)
		if err != nil {
			return fmt.Errorf("AI Service unreachable: %w", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("AI Service returned error status: %d", resp.StatusCode)
		}

		reader := bufio.NewReader(resp.Body)
		var fullContent bytes.Buffer

		for {
			line, err := reader.ReadString('\n')
			if err != nil {
				if err == io.EOF {
					break
				}
				// Nếu đứt stream giữa chừng, return error ở đây
				// sẽ khiến Transaction ROLLBACK -> User Message sẽ không bị lưu rác.
				return fmt.Errorf("stream read error: %w", err)
			}

			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}

			// Đẩy dữ liệu thô về channel cho Frontend thấy chữ chạy (Real-time)
			dataChan <- line + "\n\n"

			// Trích xuất content để gom vào bộ nhớ tạm
			if strings.HasPrefix(line, "data: ") {
				dataStr := strings.TrimPrefix(line, "data: ")
				if dataStr == "[DONE]" {
					break
				}

				var chunk struct {
					Content string `json:"content"`
				}
				if err := json.Unmarshal([]byte(dataStr), &chunk); err == nil {
					fullContent.WriteString(chunk.Content)
				}
			}
		}

		if fullContent.Len() == 0 {
			return errors.New("AI service returned empty response")
		}

		if err := s.HandleUserMessage(txRepo, session, userMsg); err != nil {
			return fmt.Errorf("failed to save user message at the end: %w", err)
		}

		aiMsg := &models.Message{
			SessionID:  sessionID,
			SenderRole: "assistant",
			Content:    fullContent.String(),
		}

		if err := txRepo.SaveMessage(aiMsg); err != nil {
			return fmt.Errorf("failed to save assistant message: %w", err)
		}

		if isGenMode {
			s.triggerMasteryAnalysis(sessionID, studentID, content, fullContent.String())
		}

		return nil
	})
}

func (s *Service) triggerMasteryAnalysis(sessionID, studentID uint, userContent, aiResponse string) {
	topicID := s.repo.GetTopicIDBySession(sessionID)
	_, err := s.celeryClient.Delay(
		"tasks.update_mastery_score",
		int(studentID),
		int(sessionID),
		userContent,
		aiResponse,
		int(topicID),
	)
	if err != nil {
		log.Printf("[Celery Error] Mastery: %v", err)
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

	buffer := make([]byte, 512)
	n, _ := dto.File.Read(buffer)
	mimeType := http.DetectContentType(buffer[:n])

	dto.File.Seek(0, io.SeekStart)

	allowedMime := map[string]bool{
		"image/jpeg": true,
		"image/png":  true,
		"image/webp": true,
	}
	if !allowedMime[mimeType] {
		return nil, errors.New("chỉ hỗ trợ định dạng ảnh (JPG, PNG, WEBP)")
	}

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

func (s *Service) HandleUserMessage(repo ChatRepository, session *models.ChatSession, msg *models.Message) error {
	if err := repo.SaveMessage(msg); err != nil {
		return fmt.Errorf("failed to save user message: %w", err)
	}

	triggerType := s.getTriggerType(session, msg)
	if triggerType == "" {
		return nil
	}

	err := s.pushAnalyzeTask(session, msg.ID, triggerType)
	if err != nil {
		log.Printf("[Celery] Error pushing analyze task: %v", err)
	}

	return nil
}

func (s *Service) ProcessMessageWithDetection(sessionID uint, studentID uint, content string, dataChan chan string, isGenMode bool) {
	if s.detectExerciseRequest(content) {
		s.sendSystemMessage(dataChan, "Đang khởi tạo bài tập mới cho bạn... 📝")

		topicID := s.repo.GetTopicIDBySession(sessionID)

		if topicID == 0 {
			// Thử lấy Topic mặc định của khối lớp nếu không tìm thấy topic cụ thể
			// Ví dụ: Lấy topic "Ôn tập tổng hợp" của khối lớp đó
			topicID = 1
			log.Printf("Warning: topicID is 0 for session %d. Checking for fallback...", sessionID)

			// Nếu vẫn không có, lúc này mới báo lỗi cho User
			s.sendSystemMessage(dataChan, "Hệ thống chưa xác định được chương trình học của lớp bạn. Vui lòng thử lại sau hoặc liên hệ giáo viên! 🛠️")
			return
		}

		err := s.PushGenQuestionTask(topicID, "medium", sessionID, content)

		if err != nil {
			s.sendSystemMessage(dataChan, "Rất tiếc, hệ thống đang bận. Vui lòng thử lại sau.")
			dataChan <- "data: [DONE]\n\n"
		}
		return
	}

	session, _ := s.repo.GetSessionByID(sessionID)
	classID := uint(1)
	if session != nil && session.ClassID != nil {
		classID = *session.ClassID
	}

	if err := s.ProcessMessageStream(sessionID, studentID, classID, content, dataChan, isGenMode); err != nil {
		log.Printf("Stream error: %v", err)
		dataChan <- `{"status": "error", "content": "Lỗi kết nối AI"}`
	}
}

// Helper để format tin nhắn hệ thống gửi về SSE
func (s *Service) sendSystemMessage(dataChan chan string, msg string) {
	payload := map[string]string{"content": msg}
	b, _ := json.Marshal(payload)
	dataChan <- fmt.Sprintf("data: %s\n\n", string(b))
}

func (s *Service) detectExerciseRequest(content string) bool {
	c := strings.ToLower(content)
	// Regex nhận diện các cụm từ phổ biến
	patterns := []string{
		`tạo.*(bài tập|câu hỏi|đề)`,
		`cho.*(bài|đề|câu hỏi)`,
		`luyện tập`,
		`kiểm tra`,
		`ra.*đề`,
		`đố.*(em|mình|tôi)`,
		`give.*exercise`,
		`test.*me`,
	}

	for _, p := range patterns {
		re := regexp.MustCompile(p)
		if re.MatchString(c) {
			return true
		}
	}
	return false
}

func (s *Service) PushGenQuestionTask(topicID uint, difficulty string, sessionID uint, userContent string) error {
	args := []interface{}{topicID, difficulty, sessionID, userContent}

	_, err := s.celeryClient.Delay("tasks.generate_math_question", args...)
	return err
}

func (s *Service) getTriggerType(session *models.ChatSession, msg *models.Message) string {
	isMilestone := s.checkMilestone(msg.Content)
	isRepetitive := s.checkRepetition(session.ID, session.StudentID)

	if isMilestone {
		return "milestone"
	}
	if isRepetitive {
		return "repetition"
	}
	return ""
}

func (s *Service) pushAnalyzeTask(session *models.ChatSession, msgID uint, triggerType string) error {
	_, err := s.celeryClient.Delay(
		"analyze_mistakes",
		session.ID,
		msgID,
		session.StudentID,
		triggerType,
	)
	return err
}

func (s *Service) checkMilestone(content string) bool {
	return milestoneRe.MatchString(content)
}

func (s *Service) checkRepetition(sessionID, studentID uint) bool {
	conn := s.redisPool.Get()
	defer conn.Close()

	// Key lưu số lượng tin nhắn của student cho session này
	key := fmt.Sprintf("count:session:%d:student:%d", sessionID, studentID)

	count, err := redis.Int(conn.Do("INCR", key))
	if err != nil {
		return false
	}

	// Set expire để dọn dẹp sau 24h
	conn.Do("EXPIRE", key, 86400)

	// Trigger nếu chạm mốc 5, 10, 15... (để tránh trigger liên tục mọi tin nhắn sau mốc 5)
	return count >= 5 && count%5 == 0
}

func (s *Service) SaveMessage(msg *models.Message) error {
	return s.repo.SaveMessage(msg)
}
