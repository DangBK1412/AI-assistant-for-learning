package chat

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"mime/multipart"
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

var milestoneRe = regexp.MustCompile(
	`(?i)(đáp án|kết quả|em làm được|bài \d+|câu \d+|giải xong|có phải|là gì|có đúng không|phải không|đúng không)`)

var foreignCharRe = regexp.MustCompile(`[\x{4e00}-\x{9fff}\x{0400}-\x{04ff}]+`)

func sanitizeChunk(chunk string) string {
	// Thay bằng space thay vì xóa trắng — tránh các token dính vào nhau
	result := foreignCharRe.ReplaceAllString(chunk, " ")
	// Dọn multiple spaces
	spaceRe := regexp.MustCompile(`\s{2,}`)
	return spaceRe.ReplaceAllString(result, " ")
}

type ChatService interface {
	ProcessMessageStream(sessionID, studentID, classID uint, content string, dataChan chan<- string, isGenMode bool) error
	// ProcessMessageMock(sessionID uint, studentID uint, classID uint, content string) (*models.Message, error)
	CreateNewChatSession(studentID uint, classID *uint, title string) (*models.ChatSession, error)
	ProcessImageUpload(dto UploadImageDTO) (map[string]interface{}, error)
	GetTokenCount(text string) int
	GetUserChatHistory(studentID uint, role string, page, pageSize int) ([]models.Message, int64, error)
	GetSessionsByStudent(studentID uint, page, pageSize int) ([]models.ChatSession, int64, error)
	GetChatHistory(sessionID uint, lastMessageID uint, pageSize int) ([]models.Message, error)

	PushGenQuestionTask(topicID uint, sessionID uint, userContent string, classID uint) error

	ProcessMessageWithDetection(sessionID uint, studentID uint, content string, dataChan chan string, isGenMode bool)
	HandleUserMessage(repo ChatRepository, session *models.ChatSession, msg *models.Message) error
	GetTopicIDBySession(sessionID uint) uint

	SaveMessage(msg *models.Message) error
	GetHub() *QuestionHub
	GetRedisPool() *redis.Pool
	GetRepo() ChatRepository
}

type AIConfigProvider interface {
	GetEffectiveConfig(classID uint) (*models.AIConfig, error)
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

func (s *Service) GetTopicIDBySession(sessionID uint) uint {
	return s.repo.GetTopicIDBySession(sessionID)
}

func (s *Service) ProcessMessageStream(sessionID, studentID, classID uint, content string, dataChan chan<- string, isGenMode bool) error {
	config, _ := s.aiConfigService.GetEffectiveConfig(classID)
	var systemPrompt string
	if isGenMode {
		// Chế độ chấm bài — yêu cầu AI phân tích, KHÔNG ra đề mới
		systemPrompt = `Bạn là giáo viên chấm bài. Học sinh vừa gửi đáp án bài tập.
NHIỆM VỤ: Nhận xét từng câu trả lời, chỉ ra lỗi sai (nếu có), giải thích ngắn gọn.
KHÔNG ra thêm bài tập mới. KHÔNG hỏi thêm câu hỏi. Chỉ nhận xét và chữa bài.`
	} else {
		systemPrompt = s.aiConfigService.BuildSystemPrompt(config)
	}
	temperature := 0.7
	if config != nil {
		temperature = s.aiConfigService.MapDifficultyToTemp(config.DifficultyLevel)
	}

	// --- BƯỚC 1: LƯU TIN NHẮN USER (TRANSACTION 1) ---
	userMsg := &models.Message{
		SessionID:  sessionID,
		SenderRole: "user",
		Content:    content,
	}
	// Sử dụng repo mặc định, không cần transaction kéo dài
	if err := s.repo.SaveMessage(userMsg); err != nil {
		return fmt.Errorf("failed to save user message: %w", err)
	}

	// --- BƯỚC 2: CHUẨN BỊ CONTEXT ---
	const windowSize = 10
	history, _ := s.repo.GetLastMessages(sessionID, windowSize)
	aiMessages := []map[string]string{
		{"role": "system", "content": systemPrompt},
	}
	for _, m := range history {
		aiMessages = append(aiMessages, map[string]string{
			"role":    m.SenderRole,
			"content": m.Content,
		})
	}
	// Gửi trực tiếp content mới nhất vào messages

	wrappedContent := fmt.Sprintf("%s\n\n[Nhắc nhở: Trả lời hoàn toàn bằng Tiếng Việt, không dùng ngôn ngữ khác]", content)

	aiMessages = append(aiMessages, map[string]string{
		"role":    "user",
		"content": wrappedContent, // ← dùng wrappedContent thay vì content
	})

	aiMessages = append(aiMessages, map[string]string{"role": "user", "content": content})

	inputContentForToken := ""
	for _, m := range aiMessages {
		inputContentForToken += m["content"] + " "
	}
	inputTokenCount := s.GetTokenCount(inputContentForToken)

	// Gửi thông tin input tokens ban đầu vào channel để frontend biết
	// (Tùy chọn: Gửi một chunk metadata trước khi stream content)
	initialMeta, _ := json.Marshal(map[string]interface{}{
		"status":       "metadata",
		"input_tokens": inputTokenCount,
	})
	dataChan <- string(initialMeta)

	// --- BƯỚC 3: GỌI AI SERVICE (KHÔNG TRANSACTION) ---
	reqBody := map[string]interface{}{
		"model":       "qwen2.5:3b",
		"messages":    aiMessages,
		"stream":      true,
		"temperature": temperature,
	}
	jsonData, _ := json.Marshal(reqBody)

	req, err := http.NewRequest("POST", s.AIServiceURL+"/v1/chat/completions", bytes.NewBuffer(jsonData))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if s.InternalKey != "" {
		req.Header.Set("X-Internal-Key", s.InternalKey)
	}

	resp, err := s.HTTPClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	// --- BƯỚC 4: ĐỌC STREAM VÀ GOM NỘI DUNG ---
	reader := bufio.NewReader(resp.Body)
	var fullContent bytes.Buffer // Dùng để lưu lại toàn bộ câu trả lời của AI
	outputTokenCount := 0

	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			if err == io.EOF {
				break
			}
			return err
		}

		line = strings.TrimSpace(line)
		if line == "" || line == "data: [DONE]" {
			continue
		}

		if strings.HasPrefix(line, "data: ") {
			dataStr := strings.TrimPrefix(line, "data: ")

			var chunk struct {
				Content string `json:"content"`
			}
			if err := json.Unmarshal([]byte(dataStr), &chunk); err == nil {
				cleaned := sanitizeChunk(chunk.Content)
				fullContent.WriteString(cleaned)

				// --- ĐẾM TOKEN OUTPUT LŨY KẾ ---
				// Lưu ý: Đếm token trên từng chunk lẻ đôi khi không chính xác
				// do tokenizer cần ngữ cảnh, nên đếm trên fullContent là chuẩn nhất.
				outputTokenCount = s.GetTokenCount(fullContent.String())

				// Đóng gói JSON bao gồm cả số token hiện tại
				payload, _ := json.Marshal(map[string]interface{}{
					"content":       cleaned,
					"output_tokens": outputTokenCount,
					"input_tokens":  inputTokenCount,
				})
				dataChan <- string(payload)
			}
		}
	}

	// --- BƯỚC 5: LƯU TIN NHẮN ASSISTANT (TRANSACTION 2) ---
	if fullContent.Len() > 0 {
		aiMsg := &models.Message{
			SessionID:  sessionID,
			SenderRole: "assistant",
			Content:    fullContent.String(),
		}
		if err := s.repo.SaveMessage(aiMsg); err != nil {
			log.Printf("Lỗi lưu tin nhắn Assistant: %v", err)
		}

		if isGenMode {
			s.triggerMasteryAnalysis(sessionID, studentID, content, fullContent.String())
		}

		s.triggerAnalyzeIfNeeded(sessionID, studentID, content, aiMsg.ID)
		// s.HandleUserMessage(s.repo, &models.ChatSession{ID: sessionID, StudentID: studentID}, aiMsg)
	}

	return nil
}

func (s *Service) triggerAnalyzeIfNeeded(sessionID, studentID uint, userContent string, userMsgID uint) {
	// 1. Kiểm tra xem đây có phải là một câu trả lời bài tập không?
	// Thêm các dấu hiệu như có số, có kết quả cụ thể, hoặc bắt đầu bằng "bài 1 là..."
	isAnswering := regexp.MustCompile(`(?i)(\d+|là|bằng|kết quả|đáp án)`).MatchString(userContent)

	// 2. Chỉ trigger khi User thực sự đang làm bài (isGenMode được kích hoạt từ trước đó)
	// Hoặc tin nhắn có chứa các từ khóa cột mốc quan trọng
	if isAnswering && s.checkMilestone(userContent) {
		s.celeryClient.Delay("analyze_mistakes", sessionID, userMsgID, studentID, "milestone")
		return
	}

	// 3. Đối với Repetition (Spam), chỉ trigger khi số lượng tin nhắn quá lớn
	if s.checkRepetition(sessionID, studentID) {
		s.celeryClient.Delay("analyze_mistakes", sessionID, userMsgID, studentID, "repetition")
	}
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

	dto.File.Seek(0, io.SeekStart)

	// Tạo form-data để gửi sang Python
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	part, _ := writer.CreateFormFile("image", dto.FileHeader.Filename)
	io.Copy(part, dto.File)
	writer.Close()

	// Gửi request sang Python AI Service
	req, _ := http.NewRequest("POST", s.AIServiceURL+"/v1/chat/solve-image", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	resp, err := s.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("AI Service Error: %v", err)
	}
	defer resp.Body.Close()

	// Parse kết quả từ Python
	var aiResult map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&aiResult); err != nil {
		return nil, err
	}

	// Gán thêm image_url để frontend hiển thị ảnh vừa upload
	aiResult["image_url"] = path

	return aiResult, nil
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

	// triggerType := s.getTriggerType(session, msg)
	// if triggerType == "" {
	// 	return nil
	// }

	// err := s.pushAnalyzeTask(session, msg.ID, triggerType)
	// if err != nil {
	// 	log.Printf("[Celery] Error pushing analyze task: %v", err)
	// }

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
			foundID := s.ClassifyTopic(content, topics)
			if foundID != 0 {
				topicID = foundID
				log.Printf("AI Selected TopicID: %d", topicID)
			} else {
				topicID = topics[0].ID
				log.Printf("AI failed to classify. Falling back to first topic ID: %d", topicID)
			}
		} else {
			log.Printf("CRITICAL: No topics found for grade %d in Database!", grade)
		}

		session, _ := s.repo.GetSessionByID(sessionID)
		classID := uint(1)
		if session != nil && session.ClassID != nil {
			classID = *session.ClassID
		}

		var systemPrompt string
		if s.aiConfigService != nil {
			config, cfgErr := s.aiConfigService.GetEffectiveConfig(classID)
			if cfgErr == nil && config != nil {
				systemPrompt = s.aiConfigService.BuildSystemPrompt(config)
			}
		}

		content = fmt.Sprintf("%s\n\n%s", systemPrompt, content)
		err = s.PushGenQuestionTask(topicID, sessionID, content, classID)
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

func (s *Service) PushGenQuestionTask(topicID uint, sessionID uint, userContent string, classID uint) error {
	args := []interface{}{topicID, sessionID, userContent, classID}
	_, err := s.celeryClient.Delay("tasks.generate_math_question", args...)
	return err
}

// func (s *Service) getTriggerType(session *models.ChatSession, msg *models.Message) string {
// 	isMilestone := s.checkMilestone(msg.Content)
// 	isRepetitive := s.checkRepetition(session.ID, session.StudentID)

// 	if isMilestone {
// 		return "milestone"
// 	}
// 	if isRepetitive {
// 		return "repetition"
// 	}
// 	return ""
// }

// func (s *Service) pushAnalyzeTask(session *models.ChatSession, msgID uint, triggerType string) error {
// 	_, err := s.celeryClient.Delay(
// 		"analyze_mistakes",
// 		session.ID,
// 		msgID,
// 		session.StudentID,
// 		triggerType,
// 	)
// 	return err
// }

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
				return // return thôi — defer close(dataChan) ở caller sẽ xử lý
			}
			dataChan <- fmt.Sprintf("data: %s\n\n", payload)

		case error:
			log.Printf("[Redis] Error: %v", v)
			return
		}
	}
}

func (s *Service) ClassifyTopic(content string, topics []models.Topic) uint {
	// Build topic list string
	var sb strings.Builder
	topicIDs := make(map[uint]bool)
	for _, t := range topics {
		sb.WriteString(fmt.Sprintf("%d. %s\n", t.ID, t.TopicName))
		topicIDs[t.ID] = true
	}

	rawID, err := s.callPythonClassify(content, sb.String())
	if err != nil {
		log.Printf("[Classify] HTTP error: %v", err)
		return 0
	}

	log.Printf("[Classify] Raw AI response: %q", rawID)

	re := regexp.MustCompile(`\d+`)
	matches := re.FindAllString(rawID, -1)

	// Thử từng số từ đầu — số hợp lệ đầu tiên nằm trong danh sách topic
	for _, m := range matches {
		id, _ := strconv.ParseUint(m, 10, 32)
		if topicIDs[uint(id)] {
			log.Printf("[Classify] Valid topic ID found: %d", id)
			return uint(id)
		}
	}

	log.Printf("[Classify] No valid topic ID in response %q", rawID)
	return 0
}

func (s *Service) callPythonClassify(userContent string, topicListStr string) (string, error) {
	// Prompt gọn hơn - không lặp lại "ID:" nhiều lần để tránh confuse model nhỏ
	prompt := fmt.Sprintf(
		"Chọn chủ đề toán phù hợp nhất với câu sau. Chỉ trả về đúng 1 số nguyên.\n\nDanh sách:\n%s\n\nCâu: \"%s\"\n\nID:",
		topicListStr, userContent,
	)

	requestBody, _ := json.Marshal(map[string]interface{}{
		"prompt": prompt,
		"model":  "qwen2.5:3b",
	})

	url := fmt.Sprintf("%s/v1/chat/classify", s.AIServiceURL)
	resp, err := s.HTTPClient.Post(url, "application/json", bytes.NewBuffer(requestBody))
	if err != nil {
		return "", fmt.Errorf("classify HTTP error: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("classify returned %d: %s", resp.StatusCode, string(body))
	}

	bodyBytes, _ := io.ReadAll(resp.Body)

	var result struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}

	if err := json.Unmarshal(bodyBytes, &result); err == nil && len(result.Choices) > 0 {
		return result.Choices[0].Message.Content, nil
	}

	return string(bodyBytes), nil
}

func (s *Service) isAnsweringExtended(sessionID uint) bool {
	// Chỉ lấy 3 tin gần nhất thay vì 5
	history, _ := s.repo.GetMessagesBySession(sessionID, 0, 3)

	for _, m := range history {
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
