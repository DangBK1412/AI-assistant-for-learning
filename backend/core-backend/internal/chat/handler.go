package chat

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	svc ChatService
}

func NewHandler(svc ChatService) *Handler {
	return &Handler{svc: svc}
}

// POST /chat-sessions/:id
func (h *Handler) SendMessage(c *gin.Context) {
	sessionIDParam := c.Param("session_id")
	sessionID, err := strconv.Atoi(sessionIDParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid Session ID"})
		return
	}

	val, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}
	studentID := val.(uint)

	var input MessageInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "message required"})
		return
	}

	c.Writer.Header().Set("Content-Type", "text/event-stream")
	c.Writer.Header().Set("Cache-Control", "no-cache")
	c.Writer.Header().Set("Connection", "keep-alive")
	c.Writer.Header().Set("X-Accel-Buffering", "no")

	dataChan := make(chan string, 30)

	go func() {
		defer close(dataChan)
		h.svc.ProcessMessageWithDetection(uint(sessionID), studentID, input.Content, dataChan, input.IsGenMode)
	}()

	c.Stream(func(w io.Writer) bool {
		select {
		case data, ok := <-dataChan:
			if !ok {
				fmt.Fprintf(w, "data: [DONE]\n\n")
				return false
			}

			cleanData := strings.TrimPrefix(data, "data: ")

			var rawText string
			var inputTokens, outputTokens int

			var temp map[string]interface{}
			if err := json.Unmarshal([]byte(cleanData), &temp); err == nil {
				// Lấy Content
				if val, ok := temp["content"].(string); ok {
					rawText = val
				}

				// Lấy InputTokens (ép kiểu an toàn từ float64 của encoding/json)
				if it, ok := temp["input_tokens"].(float64); ok {
					inputTokens = int(it)
				}

				// Lấy OutputTokens
				if ot, ok := temp["output_tokens"].(float64); ok {
					outputTokens = int(ot)
				}
			} else {
				// Nếu Service gửi text thuần không phải JSON
				rawText = cleanData
			}

			msg := StreamResponse{
				Content:      rawText,
				Role:         "assistant",
				Status:       "streaming",
				InputTokens:  inputTokens,
				OutputTokens: outputTokens,
			}

			jsonData, _ := json.Marshal(msg)
			fmt.Fprintf(w, "data: %s\n\n", jsonData)

			if flusher, ok := w.(http.Flusher); ok {
				flusher.Flush()
			}
			return true

		case <-c.Request.Context().Done():
			return false
		}
	})
}

// POST /chat-sessions
func (h *Handler) CreateSession(c *gin.Context) {
	val, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "userID not found in context"})
		return
	}
	studentID := val.(uint)

	var input struct {
		ClassID *uint  `json:"class_id"`
		Title   string `json:"title"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "error parsing request body: " + err.Error()})
		return
	}

	if input.ClassID != nil && *input.ClassID == 0 {
		input.ClassID = nil
	}

	newSession, err := h.svc.CreateNewChatSession(studentID, input.ClassID, input.Title)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Can't create chat session"})
		return
	}

	c.JSON(http.StatusCreated, newSession)
}

// POST /chat-sessions/upload-image
func (h *Handler) UploadImage(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 8<<20)

	file, header, err := c.Request.FormFile("image")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Không tìm thấy file ảnh"})
		return
	}
	defer file.Close()

	userID, _ := c.Get("userID")

	dto := UploadImageDTO{
		File:       file,
		FileHeader: header,
		UserID:     userID.(uint),
	}

	result, err := h.svc.ProcessImageUpload(dto)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

func (h *Handler) GetSessionsHandler(c *gin.Context) {
	studentIDParam := c.Param("student_id")
	var studentID uint

	if studentIDParam != "" {
		// Trường hợp Admin/Teacher xem của học sinh
		id, _ := strconv.Atoi(studentIDParam)
		studentID = uint(id)
	} else {
		// Trường hợp Student tự xem của mình (lấy từ Auth Middleware)
		val, _ := c.Get("userID")
		studentID = val.(uint)
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))

	sessions, total, err := h.svc.GetSessionsByStudent(studentID, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Không thể lấy danh sách phiên chat"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": sessions,
		"pagination": gin.H{
			"total":     total,
			"page":      page,
			"page_size": pageSize,
		},
	})
}

func (h *Handler) GetChatHistoryHandler(c *gin.Context) {
	sessionIDStr := c.Param("session_id")
	sessionID, _ := strconv.Atoi(sessionIDStr)

	// last_id là ID của tin nhắn CŨ NHẤT hiện đang hiển thị trên màn hình
	lastID, _ := strconv.Atoi(c.Query("last_id"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	messages, err := h.svc.GetChatHistory(uint(sessionID), uint(lastID), pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Không thể tải lịch sử tin nhắn"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":     messages,
		"has_more": len(messages) == pageSize,
	})
}
