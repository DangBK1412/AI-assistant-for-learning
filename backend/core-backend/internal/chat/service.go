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
	"strconv"
	"strings"
	"time"

	"github.com/DangBK1412/backend/core-backend/configs"
	"github.com/DangBK1412/backend/core-backend/internal/academic"
	"github.com/DangBK1412/backend/core-backend/internal/models"
	"github.com/DangBK1412/backend/core-backend/internal/report"
	"github.com/DangBK1412/backend/core-backend/internal/storage"
	"github.com/gocelery/gocelery"
	"github.com/gomodule/redigo/redis"
)

var milestoneRe = regexp.MustCompile(`(?i)(bài\s*\d+|câu\s*\d+|x\s*=|đáp án|kết quả|bằng|(?:\d+[\+\-\*\/])+\d+\s*=)`)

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

type AIConfigProvider interface {
	GetEffectiveConfig(studentID, classID uint) (*models.AIConfig, error)
	BuildSystemPrompt(config *models.AIConfig) string
	MapDifficultyToTemp(level int) float64
}

type Service struct {
	repo            ChatRepository
	reportService   report.ReportService
	academicService academic.AcademicService
	AIServiceURL    string
	HTTPClient      *http.Client
	aiConfig        *configs.AIConfig
	storage         storage.Storage
	InternalKey     string
	celeryClient    *gocelery.CeleryClient
	redisPool       *redis.Pool
	hub             *QuestionHub
	aiConfigService AIConfigProvider
}

func NewService(
	repo ChatRepository, reportService report.ReportService, aiURL string,
	aiConfig *configs.AIConfig, storage storage.Storage, internalKey string,
	celeryClient *gocelery.CeleryClient, redisPool *redis.Pool, hub *QuestionHub,
	academicService academic.AcademicService) *Service {
	return &Service{
		repo:            repo,
		reportService:   reportService,
		academicService: academicService,
		AIServiceURL:    aiURL,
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

func (s *Service) SetConfigProvider(p AIConfigProvider) {
	s.aiConfigService = p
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

// func (s *Service) CallPythonAIStream(prompt string, w io.Writer) error {
// 	reqBody := map[string]interface{}{
// 		"model":       "qwen2.5:3b",
// 		"messages":    []map[string]string{{"role": "user", "content": prompt}},
// 		"temperature": 0.7,
// 		"max_tokens":  1024,
// 		"stream":      true, // Bật stream cho Python
// 	}

// 	jsonData, _ := json.Marshal(reqBody)
// 	url := fmt.Sprintf("%s/v1/chat/completions", s.AIServiceURL)

// 	req, _ := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
// 	req.Header.Set("Content-Type", "application/json")
// 	if s.aiConfig != nil {
// 		req.Header.Set("X-Internal-Key", s.InternalKey)
// 	}

// 	resp, err := s.HTTPClient.Do(req)
// 	if err != nil {
// 		return err
// 	}
// 	defer resp.Body.Close()

// 	reader := bufio.NewReader(resp.Body)
// 	for {
// 		line, err := reader.ReadBytes('\n')
// 		if err != nil {
// 			if err == io.EOF {
// 				break
// 			}
// 			return err
// 		}

// 		// Ghi trực tiếp dòng này xuống Response của Client (Frontend)
// 		w.Write(line)

// 		// Ép Go đẩy dữ liệu đi ngay (Flush)
// 		if f, ok := w.(http.Flusher); ok {
// 			f.Flush()
// 		}
// 	}
// 	return nil
// }

func (s *Service) GetTopicIDBySession(sessionID uint) uint {
	return s.repo.GetTopicIDBySession(sessionID)
}

func (s *Service) ProcessMessageStream(sessionID, studentID, classID uint, content string, dataChan chan<- string, isGenMode bool) error {
	config, err := s.aiConfigService.GetEffectiveConfig(studentID, classID)
	if err != nil {
		log.Printf("Error getting AI config for student %d in class %d: %v. Using default config.", studentID, classID, err)
	}
	// 2. Tạo System Prompt dựa trên cấu hình (Socrates, Chi tiết,...)
	systemPrompt := s.aiConfigService.BuildSystemPrompt(config)

	// 3. Tính toán Temperature dựa trên độ khó
	temperature := 0.7
	if config != nil {
		temperature = s.aiConfigService.MapDifficultyToTemp(config.DifficultyLevel)
	}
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
				"content": systemPrompt,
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
			"temperature": temperature,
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
		grade, err := s.academicService.GetStudentGradeByStudentID(studentID)
		if err != nil || grade == 0 {
			log.Printf("Warning: Could not find grade for student %d, defaulting to grade 6", studentID)
			grade = 6
		}

		topicID := uint(1)

		topics, err := s.repo.GetTopicsByGrade(grade)

		if err != nil {
			log.Printf("DB Error when getting topics: %v", err)
		}

		if len(topics) > 0 {
			log.Printf("Session %d: Classifying among %d topics...", sessionID, len(topics))

			var topicListStr string
			for _, t := range topics {
				topicListStr += fmt.Sprintf("ID: %d - %s\n", t.ID, t.TopicName)
			}

			// Gọi AI phân loại
			foundID := s.ClassifyTopic(content, topicListStr)

			if foundID != 0 {
				topicID = foundID
				log.Printf("AI Selected TopicID: %d", topicID)
			} else {
				// Nếu AI trả về 0 hoặc lỗi, dùng Topic đầu tiên của khối lớp đó thay vì để ID 0
				topicID = topics[0].ID
				log.Printf("AI failed to classify. Falling back to first topic ID: %d", topicID)
			}
		} else {
			log.Printf("CRITICAL: No topics found for grade %d in Database!", grade)
			// Trường hợp này topicID sẽ giữ giá trị 1 (mặc định)
		}

		// Đẩy Task sang Celery (Lúc này chắc chắn topicID > 0)
		err = s.PushGenQuestionTask(topicID, "medium", sessionID, content)

		if err != nil {
			log.Printf("Push Task Error: %v", err)
			s.sendSystemMessage(dataChan, "Hệ thống đang bận xử lý, vui lòng đợi giây lát.")
		}

		s.ListenRedisAndStream(sessionID, dataChan)
		return
	}

	effectiveGenMode := isGenMode

	isMultipleAnswers := strings.Contains(strings.ToLower(content), "bài") || strings.Contains(content, ":")

	if !effectiveGenMode {
		// Nếu khớp Milestone HOẶC có cấu trúc liệt kê bài tập
		// VÀ Lịch sử có dấu hiệu AI đã giao bài
		if (s.checkMilestone(content) || isMultipleAnswers) && s.isAnsweringExtended(sessionID) {
			effectiveGenMode = true
			log.Printf("[EduAI] User gửi danh sách đáp án. Kích hoạt phân tích Mastery tập trung.")
		}
	}

	session, _ := s.repo.GetSessionByID(sessionID)
	classID := uint(1)
	if session != nil && session.ClassID != nil {
		classID = *session.ClassID
	}

	if err := s.ProcessMessageStream(sessionID, studentID, classID, content, dataChan, effectiveGenMode); err != nil {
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

func (s *Service) ListenRedisAndStream(sessionID uint, dataChan chan string) {
	conn := s.redisPool.Get()
	defer conn.Close()

	psc := redis.PubSubConn{Conn: conn}
	channelName := fmt.Sprintf("chat_stream_%d", sessionID)
	psc.Subscribe(channelName)

	log.Printf("[Redis] Subscribed to %s", channelName)

	for {
		switch v := psc.Receive().(type) {
		case redis.Message:
			payload := string(v.Data)
			if payload == "[DONE]" {
				log.Printf("[Redis] Stream [DONE] for session %d", sessionID)
				dataChan <- "data: [DONE]\n\n" // Tín hiệu kết thúc cho Frontend
				return
			}
			// Chuyển tiếp chunk từ Python sang dataChan của SSE
			dataChan <- fmt.Sprintf("data: %s\n\n", payload)

		case error:
			log.Printf("[Redis] Error: %v", v)
			return
		}
	}
}

func (s *Service) ClassifyTopic(content string, topicList string) uint {
	rawID, err := s.callPythonClassify(content, topicList)
	if err != nil {
		return 0
	}

	// Nếu Python trả về JSON là {"choices": [...]} thì rawID sẽ là nội dung Content
	// Hãy dùng Regex bắt số nhưng ưu tiên số cuối cùng nếu có dạng "ID: 5"
	re := regexp.MustCompile(`\d+`)
	matches := re.FindAllString(rawID, -1)

	if len(matches) > 0 {
		// Lấy số cuối cùng trong chuỗi để tránh bắt nhầm số 1 ở nhãn "ID: 1"
		lastMatch := matches[len(matches)-1]
		id, _ := strconv.ParseUint(lastMatch, 10, 32)
		return uint(id)
	}
	return 0
}

func (s *Service) callPythonClassify(userContent string, topicListStr string) (string, error) {
	// 1. Chuẩn bị Prompt (giữ nguyên)
	prompt := fmt.Sprintf(`[SYSTEM]: Bạn là máy phân loại dữ liệu.
		[DANH SÁCH CHỦ ĐỀ]:
		%s
		[TIN NHẮN]: "%s"
		[YÊU CẦU]: Chỉ trả về DUY NHẤT con số ID. Không giải thích, không thêm chữ. Ví dụ: "5"`,
		topicListStr, userContent)
	// 2. Tạo body request (giữ nguyên)
	requestBody, _ := json.Marshal(map[string]interface{}{
		"prompt": prompt,
		"model":  "qwen2.5:3b",
	})

	url := fmt.Sprintf("%s/v1/chat/classify", s.AIServiceURL)
	// 3. Gửi request (Sửa localhost thành tên container nếu dùng Docker)
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(requestBody))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	// 4. Đọc và Parse kết quả bằng struct 'result'
	var result struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}

	bodyBytes, _ := io.ReadAll(resp.Body)
	log.Printf("Raw AI Classify Response: %s", string(bodyBytes))

	if err := json.Unmarshal(bodyBytes, &result); err != nil {
		return "", fmt.Errorf("unmarshal error: %v", err)
	}

	// 5. Kiểm tra dữ liệu trả về từ mảng Choices
	if len(result.Choices) > 0 {
		return result.Choices[0].Message.Content, nil
	}

	return "", fmt.Errorf("AI response is empty")
}

func (s *Service) isAnsweringExtended(sessionID uint) bool {
	// Lấy 5 tin nhắn gần nhất để bao quát khoảng cách 2-3 tin
	history, _ := s.repo.GetMessagesBySession(sessionID, 0, 5)

	for _, m := range history {
		// Nếu trong 5 tin gần nhất, AI có đưa ra một bài tập/câu hỏi
		if m.SenderRole == "assistant" && s.containsExerciseKeywords(m.Content) {
			return true
		}
	}
	return false
}

func (s *Service) containsExerciseKeywords(text string) bool {
	// Các từ khóa AI hay dùng khi ra đề cho học sinh TDTU/EduAI
	indicators := []string{"?", "hãy giải", "tính", "tìm x", "đáp án là gì", "bài tập:"}
	t := strings.ToLower(text)
	for _, ind := range indicators {
		if strings.Contains(t, ind) {
			return true
		}
	}
	return false
}
