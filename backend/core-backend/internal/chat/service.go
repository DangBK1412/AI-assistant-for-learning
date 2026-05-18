package chat

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"regexp"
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

type ChatService interface {
	ProcessMessageStream(sessionID, studentID, classID uint, content string, dataChan chan<- string, isGenMode bool) error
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

func buildModeInstruction(mode AIMode) string {
	switch mode {
	case ModeConfirm:
		return `
Bạn đang ở chế độ KIỂM TRA KẾT QUẢ.
- Chỉ trả lời đúng/sai
- Nếu sai: sửa ngắn gọn
- KHÔNG giải dài dòng
- Trả lời tối đa 2 câu
`
	case ModeHint:
		return `
Bạn đang ở chế độ GỢI Ý.
- KHÔNG đưa đáp án
- Chỉ hướng dẫn từng bước nhỏ
- Đặt câu hỏi gợi mở nếu cần
`
	case ModeSolve:
		return `
Bạn đang ở chế độ GIẢI BÀI.
- Giải chi tiết từng bước
- Dùng LaTeX $...$
- Trình bày rõ ràng như giáo viên
`
	default:
		return ""
	}
}

func (s *Service) ProcessMessageStream(
	sessionID, studentID, classID uint,
	content string,
	dataChan chan<- string,
	isGenMode bool,
) error {
	config, _ := s.aiConfigService.GetEffectiveConfig(classID)

	// ── Build system prompt ────────────────────────────────────────────────
	var systemPrompt string
	if isGenMode {
		systemPrompt = `Bạn là giáo viên toán THCS chấm bài.

QUY TẮC BẮT BUỘC:
- Xác nhận ĐÚNG hoặc SAI cho từng câu, KHÔNG làm gì khác
- Nếu ĐÚNG: chỉ viết "✓ Đúng" và 1 câu khen ngắn
- Nếu SAI: chỉ ra lỗi cụ thể + kết quả đúng, tối đa 2 câu
- TUYỆT ĐỐI không thêm lý thuyết, không đề xuất cách viết khác
- TUYỆT ĐỐI không bịa thêm thông tin toán học không có trong bài
- Trả lời tối đa 5 dòng`
	} else {
		systemPrompt = s.aiConfigService.BuildSystemPrompt(config)
	}

	// ── Đọc active exercise từ Redis (1 lần duy nhất) ─────────────────────
	activeExerciseJSON := s.GetActiveExercise(sessionID)

	// Inject bài tập vào system prompt nếu đang giải
	if activeExerciseJSON == "" && s.GetSessionCurrentTopic(sessionID) != 0 {
		lastMsgs, err := s.repo.GetLastMessages(sessionID, 6)
		if err == nil {
			for _, m := range lastMsgs {
				if m.SenderRole == "assistant" && s.containsExerciseKeywords(m.Content) {
					// Tạo active_exercise tạm từ DB
					tmpEx, _ := json.Marshal(map[string]interface{}{
						"question":   m.Content,
						"topic_id":   s.GetSessionCurrentTopic(sessionID),
						"message_id": m.ID,
					})
					activeExerciseJSON = string(tmpEx)

					// Cache lại vào Redis để lần sau không cần query DB
					conn := s.redisPool.Get()
					conn.Do("SETEX",
						fmt.Sprintf("active_exercise:%d", sessionID),
						3600,
						activeExerciseJSON,
					)
					conn.Close()

					log.Printf("[EduAI] Restored active_exercise from DB for session %d", sessionID)
					break
				}
			}
		}
	}

	// Detect grading mode muộn: có bài tập active + học sinh đang nộp đáp án
	if !isGenMode && activeExerciseJSON != "" && s.isSubmittingAnswer(content) {
		isGenMode = true
		log.Printf("[EduAI] Active exercise + answer detected → grading mode")
	}

	// ── Temperature ────────────────────────────────────────────────────────
	temperature := 0.7
	if isGenMode {
		temperature = 0.3
	} else if config != nil {
		temperature = s.aiConfigService.MapDifficultyToTemp(config.DifficultyLevel)
	}

	mode := detectAIMode(content)
	modeInstruction := buildModeInstruction(mode)
	switch mode {
	case ModeConfirm:
		temperature = 0.2
	case ModeHint:
		temperature = 0.5
	case ModeSolve:
		temperature = 0.7
	}

	log.Printf("[AI MODE] %s | content: %s", mode, content)

	// ── Lưu user message ───────────────────────────────────────────────────
	userMsg := &models.Message{
		SessionID:  sessionID,
		SenderRole: "user",
		Content:    content,
	}
	if err := s.repo.SaveMessage(userMsg); err != nil {
		return fmt.Errorf("failed to save user message: %w", err)
	}

	// ── Build conversation history ─────────────────────────────────────────
	const windowSize = 15

	sessionSummary := s.GetSessionSummary(sessionID)
	if sessionSummary == "" {
		historyForSummary, _ := s.repo.GetLastMessages(sessionID, 30)
		if len(historyForSummary) > 0 {
			if summary, err := s.summarizeSessionHistory(historyForSummary); err == nil && summary != "" {
				s.SetSessionSummary(sessionID, summary)
				sessionSummary = summary
			}
		}
	}

	history, _ := s.repo.GetLastMessages(sessionID, windowSize)

	aiMessages := []map[string]string{
		{
			"role":    "system",
			"content": systemPrompt + "\n" + modeInstruction,
		},
	}

	// FIX 3: chỉ inject summary 1 lần, không inject 2 lần
	if sessionSummary != "" {
		aiMessages = append(aiMessages, map[string]string{
			"role":    "system",
			"content": "SESSION MEMORY: " + sessionSummary,
		})
	}

	for _, m := range history {
		aiMessages = append(aiMessages, map[string]string{
			"role":    m.SenderRole,
			"content": m.Content,
		})
	}

	// ── Token count + metadata ─────────────────────────────────────────────
	inputContentForToken := ""
	for _, m := range aiMessages {
		inputContentForToken += m["content"] + " "
	}
	inputTokenCount := s.GetTokenCount(inputContentForToken)

	initialMeta, _ := json.Marshal(map[string]interface{}{
		"status":       "metadata",
		"input_tokens": inputTokenCount,
	})
	dataChan <- string(initialMeta)

	// ── Gọi AI agent ───────────────────────────────────────────────────────
	reqBody := map[string]interface{}{
		"model":       "qwen2.5:3b",
		"messages":    aiMessages,
		"stream":      false,
		"temperature": temperature,
		// "max_tokens":  512,
		"top_p":      0.9,
		"session_id": sessionID,
		"class_id":   classID,
		"provider": "openai",
	}

	jsonData, _ := json.Marshal(reqBody)
	req, err := http.NewRequest("POST", s.AIServiceURL+"/v1/chat/agent", bytes.NewBuffer(jsonData))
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

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("AI Service returned status %d: %s", resp.StatusCode, string(bodyBytes))
	}

	var agentResp struct {
		Response    string `json:"response"`
		ActionTaken string `json:"action_taken"`
	}
	if err := json.Unmarshal(bodyBytes, &agentResp); err != nil {
		return err
	}

	// ── Xử lý response ────────────────────────────────────────────────────
	responseText := agentResp.Response
	outputTokenCount := s.GetTokenCount(responseText)

	payload, _ := json.Marshal(map[string]interface{}{
		"content":       responseText,
		"output_tokens": outputTokenCount,
		"input_tokens":  inputTokenCount,
		"status":        "completed",
	})
	dataChan <- string(payload)

	if responseText == "" {
		return nil
	}

	// FIX 1: lưu AI message đúng 1 lần
	aiMsg := &models.Message{
		SessionID:  sessionID,
		SenderRole: "assistant",
		Content:    responseText,
	}
	if err := s.repo.SaveMessage(aiMsg); err != nil {
		log.Printf("Lỗi lưu tin nhắn Assistant: %v", err)
	}

	// FIX 2: xoá active_exercise đúng 1 lần, chỉ khi isGenMode
	if isGenMode {
		conn := s.redisPool.Get()
		conn.Do("DEL", fmt.Sprintf("active_exercise:%d", sessionID))
		conn.Close()
		log.Printf("[EduAI] Active exercise cleared for session %d", sessionID)

		s.triggerMasteryAnalysis(sessionID, studentID, content, responseText)
	}

	s.triggerAnalyzeIfNeeded(sessionID, studentID, content, aiMsg.ID)

	// // Summarize mỗi 3 message để không block response
	// conn := s.redisPool.Get()
	// msgCountKey := fmt.Sprintf("msg_count:%d", sessionID)
	// msgCount, _ := redis.Int(conn.Do("INCR", msgCountKey))
	// conn.Do("EXPIRE", msgCountKey, 86400)
	// conn.Close()

	// if msgCount%3 == 0 {
	// 	go func() {
	// 		recentHistory, _ := s.repo.GetLastMessages(sessionID, 20)
	// 		if summary, err := s.summarizeSessionHistory(recentHistory); err == nil && summary != "" {
	// 			s.SetSessionSummary(sessionID, summary)
	// 		}
	// 	}()
	// }

	return nil
}

func (s *Service) triggerAnalyzeIfNeeded(sessionID, studentID uint, userContent string, userMsgID uint) {
	isAnswering := regexp.MustCompile(`(?i)(\d+|là|bằng|kết quả|đáp án)`).MatchString(userContent)

	if isAnswering && s.checkMilestone(userContent) {
		s.celeryClient.Delay("analyze_mistakes", sessionID, userMsgID, studentID, "milestone")
		return
	}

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
		return len(strings.Fields(text))
	}

	ids, _ := s.aiConfig.EncodeText(text)
	return len(ids)
}

func (s *Service) GetSessionSummary(sessionID uint) string {
	conn := s.redisPool.Get()
	defer conn.Close()

	key := fmt.Sprintf("session_summary:%d", sessionID)
	summary, err := redis.String(conn.Do("GET", key))
	if err != nil {
		return ""
	}
	return summary
}

func (s *Service) SetSessionSummary(sessionID uint, summary string) {
	conn := s.redisPool.Get()
	defer conn.Close()

	key := fmt.Sprintf("session_summary:%d", sessionID)
	conn.Do("SET", key, summary)
	conn.Do("EXPIRE", key, 86400)
}

func (s *Service) summarizeSessionHistory(history []models.Message) (string, error) {
	if len(history) == 0 {
		return "", nil
	}

	var lines []string
	var lastAIQuestion string
	for _, m := range history {
		role := m.SenderRole
		if role == "assistant" {
			role = "AI"
			// Check if this is a question (contains math or exercise keywords)
			if s.containsExerciseKeywords(m.Content) || strings.Contains(strings.ToLower(m.Content), "giải") || strings.Contains(strings.ToLower(m.Content), "tính") {
				lastAIQuestion = m.Content
			}
		}
		lines = append(lines, fmt.Sprintf("%s: %s", strings.Title(role), m.Content))
	}

	prompt := "Hãy tóm tắt ngắn gọn phiên chat sau bằng tiếng Việt. Chỉ giữ lại: chủ đề chính, câu hỏi hiện tại của học sinh, và trạng thái cuộc trò chuyện. Nếu có câu hỏi từ AI, hãy giữ lại câu hỏi đó. Trả về không quá 3 câu.\n\n"
	if lastAIQuestion != "" {
		prompt += "Câu hỏi gần nhất từ AI: " + lastAIQuestion + "\n\n"
	}
	prompt += strings.Join(lines, "\n")

	reqBody := map[string]interface{}{
		"model": "qwen2.5:3b",
		"messages": []map[string]string{
			{"role": "system", "content": "Bạn là một trợ lý tóm tắt nội dung chat cho AI. Hãy viết câu tóm tắt ngắn gọn và chính xác, đặc biệt giữ lại câu hỏi nếu có."},
			{"role": "user", "content": prompt},
		},
		"stream":      false,
		"temperature": 0.2,
	}

	jsonData, _ := json.Marshal(reqBody)
	req, err := http.NewRequest("POST", s.AIServiceURL+"/v1/chat/agent", bytes.NewBuffer(jsonData))
	if err != nil {
		return "", err
	}

	req.Header.Set("Content-Type", "application/json")
	if s.InternalKey != "" {
		req.Header.Set("X-Internal-Key", s.InternalKey)
	}

	resp, err := s.HTTPClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("AI Service returned status %d: %s", resp.StatusCode, string(bodyBytes))
	}

	var agentResp struct {
		Response string `json:"response"`
	}
	if err := json.Unmarshal(bodyBytes, &agentResp); err != nil {
		return "", err
	}

	return strings.TrimSpace(agentResp.Response), nil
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

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	part, _ := writer.CreateFormFile("image", dto.FileHeader.Filename)
	io.Copy(part, dto.File)
	writer.Close()

	req, _ := http.NewRequest("POST", s.AIServiceURL+"/v1/chat/solve-image", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	resp, err := s.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("AI Service Error: %v", err)
	}
	defer resp.Body.Close()

	var aiResult map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&aiResult); err != nil {
		return nil, err
	}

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
	return nil
}

func (s *Service) ProcessMessageWithDetection(sessionID uint, studentID uint, content string, dataChan chan string, isGenMode bool) {
	if s.detectExerciseRequest(content) {
		grade, err := s.academicService.GetStudentGradeByStudentID(studentID)
		if err != nil || grade == 0 {
			grade = 6
		}

		topicID := uint(1)
		topics, err := s.repo.GetTopicsByGrade(grade)
		if err != nil {
			log.Printf("DB Error when getting topics: %v", err)
		}

		if len(topics) > 0 {
			classifyContent := content

			// Resolve anaphora: "chu de nay" -> lay history
			if s.hasAnaphoraReference(content) {
				// Thu lay topic tu Redis truoc (nhanh nhat)
				cachedTopicID := s.GetSessionCurrentTopic(sessionID)
				if cachedTopicID != 0 {
					topicID = cachedTopicID
					log.Printf("[ClassifyTopicRAG] Using cached topic_id=%d from Redis", topicID)
					goto pushTask
				}

				// Fallback: lay history de classify
				history, _ := s.repo.GetLastMessages(sessionID, 5)
				if len(history) > 0 {
					var contextParts []string
					for _, m := range history {
						contextParts = append(contextParts, m.Content)
					}
					contextParts = append(contextParts, content)
					classifyContent = strings.Join(contextParts, " ")
				}
			}

			foundID := s.ClassifyTopicRAG(classifyContent, topics)
			if foundID != 0 {
				topicID = foundID
				log.Printf("[ClassifyTopicRAG] Selected TopicID: %d", topicID)
			} else {
				// Last resort: dung cached topic neu co
				if cached := s.GetSessionCurrentTopic(sessionID); cached != 0 {
					topicID = cached
					log.Printf("[ClassifyTopicRAG] Fallback to cached topic_id=%d", topicID)
				} else {
					topicID = topics[0].ID
					log.Printf("[ClassifyTopicRAG] Fallback to first topic ID: %d", topicID)
				}
			}
		}

	pushTask:
		session, _ := s.repo.GetSessionByID(sessionID)
		classID := uint(1)
		if session != nil && session.ClassID != nil {
			classID = *session.ClassID
		}

		err = s.PushGenQuestionTask(topicID, sessionID, content, classID)
		if err != nil {
			log.Printf("Push Task Error: %v", err)
			s.sendSystemMessage(dataChan, "Hệ thống đang bận xử lý, vui lòng đợi giây lát.")
		}

		s.ListenRedisAndStream(sessionID, dataChan)
		return
	}

	// Detect hoc sinh dang nop dap an
	effectiveGenMode := isGenMode

	if !effectiveGenMode {
		// Ưu tiên check active_exercise trước (chính xác nhất)
		activeExercise := s.GetActiveExercise(sessionID)
		activeTopicID := s.GetSessionCurrentTopic(sessionID)

		hasActiveContext := activeExercise != "" || activeTopicID != 0

		if hasActiveContext && s.isSubmittingAnswer(content) {
			effectiveGenMode = true
			log.Printf("[EduAI] Detected answer submission, activeExercise=%v, topicID=%d",
				activeExercise != "", activeTopicID)
		} else if !hasActiveContext {
			// Fallback: check DB history
			isMultipleAnswers := strings.Contains(strings.ToLower(content), "bài") ||
				strings.Contains(content, ":")
			if (s.checkMilestone(content) || isMultipleAnswers) && s.isAnsweringExtended(sessionID) {
				effectiveGenMode = true
			}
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

func (s *Service) isSubmittingAnswer(content string) bool {
	c := strings.ToLower(strings.TrimSpace(content))

	answerPatterns := []string{
		"kết quả", "ket qua", "đáp án", "dap an",
		"bằng", "bang", "= ", "là ",
		"em nghĩ", "em nghi", "em làm được",
		"giải được", "tính ra",
		"tôi trả lời", "câu trả lời",
		"bài 1", "bài 2", "câu 1", "câu 2",
		"phải không", "phai khong",
		"đúng không", "dung khong",
	}
	for _, p := range answerPatterns {
		if strings.Contains(c, p) {
			return true
		}
	}

	// Numeric only
	numericOnly := regexp.MustCompile(`^[\d\s\,\.\;\-\+\/\(\)]+$`)
	if numericOnly.MatchString(strings.TrimSpace(content)) && len(content) > 1 {
		return true
	}

	// FIX: set notation answer — "A={...}, B={...}" hoặc "{-4, -2, 1, 3}"
	setNotation := regexp.MustCompile(`[A-Za-z]?\s*=?\s*\{[\d\s\,\.\;\-\+]+\}`)
	if setNotation.MatchString(content) {
		return true
	}

	// FIX: chỉ có chữ cái + số + dấu phân cách → likely là đáp án liệt kê
	// VD: "-4 -2 1 3" hoặc "-4; -2; 1; 3"
	listAnswer := regexp.MustCompile(`^[\d\s\,\.\;\-\+A-Za-z\{\}]+$`)
	if listAnswer.MatchString(strings.TrimSpace(content)) && len(content) > 3 {
		return true
	}

	return false
}

func (s *Service) verifyAnswerMatchesTopic(sessionID uint, content string) bool {
	activeTopicID := s.GetSessionCurrentTopic(sessionID)
	if activeTopicID == 0 {
		return true // No active topic, allow any answer
	}

	// Get topic name or keywords to verify relevance
	// For now, assume if there's an active topic, the answer is relevant
	// This can be enhanced with more sophisticated matching
	return true
}

// hasAnaphoraReference kiem tra cau co chua tham chieu nguoc (anaphora) khong
func (s *Service) hasAnaphoraReference(content string) bool {
	c := strings.ToLower(content)
	patterns := []string{
		"chủ đề này", "chu de nay",
		"chủ đề đó", "chu de do",
		"bài này", "bai nay",
		"cái này", "cai nay",
		"phần này", "phan nay",
		"topic này",
		"chủ đề trên", "chu de tren",
		"nội dung này", "noi dung nay",
		"vừa hỏi", "vua hoi",
		"vừa học", "vua hoc",
		"đó", // "chu de do", "bai do"
	}
	for _, p := range patterns {
		if strings.Contains(c, p) {
			return true
		}
	}
	return false
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func (s *Service) sendSystemMessage(dataChan chan string, msg string) {
	payload := map[string]string{"content": msg}
	b, _ := json.Marshal(payload)
	dataChan <- fmt.Sprintf("data: %s\n\n", string(b))
}

func (s *Service) detectExerciseRequest(content string) bool {
	c := strings.ToLower(content)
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

func (s *Service) GetActiveExercise(sessionID uint) string {
	conn := s.redisPool.Get()
	defer conn.Close()

	key := fmt.Sprintf("active_exercise:%d", sessionID)
	val, err := redis.String(conn.Do("GET", key))
	if err != nil {
		return ""
	}
	return val
}

func (s *Service) PushGenQuestionTask(topicID uint, sessionID uint, userContent string, classID uint) error {
	args := []interface{}{topicID, sessionID, userContent, classID}
	_, err := s.celeryClient.Delay("tasks.generate_math_question", args...)
	if err != nil {
		return err
	}

	// Luu topic hien tai vao Redis de resolve anaphora va detect gen mode
	conn := s.redisPool.Get()
	defer conn.Close()
	key := fmt.Sprintf("session_topic:%d", sessionID)
	conn.Do("SET", key, topicID)
	conn.Do("EXPIRE", key, 3600) // 1 gio

	log.Printf("[PushGenQuestionTask] Saved topic_id=%d for session=%d", topicID, sessionID)
	return nil
}
func (s *Service) GetSessionCurrentTopic(sessionID uint) uint {
	conn := s.redisPool.Get()
	defer conn.Close()

	key := fmt.Sprintf("session_topic:%d", sessionID)
	val, err := redis.Uint64(conn.Do("GET", key))
	if err != nil {
		return 0
	}
	return uint(val)
}

func (s *Service) checkMilestone(content string) bool {
	return milestoneRe.MatchString(content)
}

func (s *Service) checkRepetition(sessionID, studentID uint) bool {
	conn := s.redisPool.Get()
	defer conn.Close()

	key := fmt.Sprintf("count:session:%d:student:%d", sessionID, studentID)

	count, err := redis.Int(conn.Do("INCR", key))
	if err != nil {
		return false
	}

	conn.Do("EXPIRE", key, 86400)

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
				return
			}

			var msg map[string]interface{}
			if err := json.Unmarshal([]byte(payload), &msg); err != nil {
				dataChan <- payload
				continue
			}

			status, _ := msg["status"].(string)

			if status == "completed" {
				b, _ := json.Marshal(map[string]interface{}{
					"status":        "completed",
					"message_id":    msg["message_id"],
					"engine_topic":  msg["engine_topic"],
					"engine_params": msg["engine_params"],
					"content":       "",
				})
				dataChan <- string(b)
				return
			}

			if status == "error" {
				errMsg, _ := msg["content"].(string)
				b, _ := json.Marshal(map[string]interface{}{
					"status":  "error",
					"content": errMsg,
				})
				dataChan <- string(b)
				return
			}

			textContent, _ := msg["content"].(string)
			if textContent == "" {
				continue
			}

			b, _ := json.Marshal(map[string]interface{}{
				"content": textContent,
				"status":  "streaming",
			})
			dataChan <- string(b)

		case error:
			log.Printf("[Redis] Error: %v", v)
			return
		}
	}
}

// ClassifyTopicRAG - thay the ClassifyTopic cu
// Goi Python /classify-topic-rag voi full topic list
// Python dung keyword match + RAG vector search de chon topic chinh xac
func (s *Service) ClassifyTopicRAG(content string, topics []models.Topic) uint {
	type TopicItem struct {
		ID   uint   `json:"id"`
		Name string `json:"name"`
	}

	topicItems := make([]TopicItem, len(topics))
	for i, t := range topics {
		topicItems[i] = TopicItem{ID: t.ID, Name: t.TopicName}
	}

	payload := map[string]interface{}{
		"user_content": content,
		"topics":       topicItems,
	}
	jsonData, _ := json.Marshal(payload)

	url := fmt.Sprintf("%s/v1/chat/classify-topic-rag", s.AIServiceURL)
	resp, err := s.HTTPClient.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		log.Printf("[ClassifyTopicRAG] HTTP error: %v", err)
		return 0
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		log.Printf("[ClassifyTopicRAG] Error status %d: %s", resp.StatusCode, string(body))
		return 0
	}

	var result struct {
		TopicID uint   `json:"topic_id"`
		Method  string `json:"method"`
		Score   int    `json:"score"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		log.Printf("[ClassifyTopicRAG] Decode error: %v", err)
		return 0
	}

	log.Printf("[ClassifyTopicRAG] topic_id=%d method=%s score=%d", result.TopicID, result.Method, result.Score)
	return result.TopicID
}

// ClassifyTopic - giu lai de khong break code cu, goi ClassifyTopicRAG
func (s *Service) ClassifyTopic(content string, topics []models.Topic) uint {
	return s.ClassifyTopicRAG(content, topics)
}

func (s *Service) isAnsweringExtended(sessionID uint) bool {
	// Ưu tiên Redis active_exercise (chính xác nhất)
	if s.GetActiveExercise(sessionID) != "" {
		return true
	}

	// Fallback: check 10 message gần nhất (tăng từ 3 → 10)
	history, _ := s.repo.GetMessagesBySession(sessionID, 0, 10)
	for _, m := range history {
		if m.SenderRole == "assistant" && s.containsExerciseKeywords(m.Content) {
			return true
		}
	}
	return false
}

func (s *Service) containsExerciseKeywords(text string) bool {
	indicators := []string{
		// Cũ (giữ lại)
		"?", "hãy giải", "tính", "tìm x", "đáp án là gì", "bài tập:",
		// Thêm mới — bao phủ các dạng bài tập THCS phổ biến
		"hãy", "hãy tìm", "hãy sắp xếp", "hãy liệt kê", "hãy xác định",
		"hãy viết", "hãy chứng minh", "hãy rút gọn",
		"sắp xếp", "liệt kê", "xác định", "tìm tập hợp",
		"cho biết", "cho tập hợp", "cho hình", "cho tam giác",
		"tập hợp", "phần tử", "thuộc", "không thuộc",
	}
	t := strings.ToLower(text)
	for _, ind := range indicators {
		if strings.Contains(t, ind) {
			return true
		}
	}
	return false
}
