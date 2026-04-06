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

// data structure for math request
type MathRequest struct {
	Expression string `json:"expression" binding:"required"`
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

	// 1. Thiết lập Header SSE chuẩn
	c.Writer.Header().Set("Content-Type", "text/event-stream")
	c.Writer.Header().Set("Cache-Control", "no-cache")
	c.Writer.Header().Set("Connection", "keep-alive")
	c.Writer.Header().Set("X-Accel-Buffering", "no") // Quan trọng cho Nginx

	dataChan := make(chan string, 30)

	go func() {
		defer close(dataChan)

		// // Bước A: Gửi trạng thái đang xử lý cho UI
		// dataChan <- `{"status": "processing", "content": "Đang khởi tạo bài tập..."}`

		// // Bước B: Kích hoạt Task qua Service (đã sửa ở bước trước)
		// topicID := h.svc.GetTopicIDBySession(uint(sessionID))

		// if topicID == 0 {
		// 	// Thử lấy 1 topic đại diện cho khối lớp (Ví dụ: khối 6 luôn lấy topicID 1)
		// 	log.Println("Fallback topic used because ID was 0")
		// 	topicID = 1 // ID an toàn có trong DB
		// }
		// err := h.svc.PushGenQuestionTask(topicID, "medium", uint(sessionID), input.Content)
		// if err != nil {
		// 	log.Printf("Error pushing gen question task: %v", err)
		// 	return
		// }

		// // Bước C: Lắng nghe kết quả stream từ Redis Pub/Sub
		// // Sử dụng Pool từ Service đã khởi tạo trong main.go
		// conn := h.svc.GetRedisPool().Get()
		// defer conn.Close()

		// psc := redis.PubSubConn{Conn: conn}
		// channelName := fmt.Sprintf("chat_stream_%d", sessionID)
		// psc.Subscribe(channelName)

		// for {
		// 	select {
		// 	case <-c.Request.Context().Done():
		// 		return
		// 	default:
		// 		switch v := psc.Receive().(type) {
		// 		case redis.Message:
		// 			payload := string(v.Data)
		// 			if payload == "[DONE]" {
		// 				return
		// 			}
		// 			dataChan <- payload
		// 		case error:
		// 			log.Printf("Redis PubSub error: %v", v)
		// 			return
		// 		}
		// 	}
		// }

		// Logic Chat thường (Gọi qua ProcessMessageWithDetection của Service)
		h.svc.ProcessMessageWithDetection(uint(sessionID), studentID, input.Content, dataChan, input.IsGenMode)

	}()

	// 2. Streaming Loop (Đồng nhất format cho cả 2 mode)
	c.Stream(func(w io.Writer) bool {
		select {
		case data, ok := <-dataChan:
			if !ok {
				fmt.Fprintf(w, "data: [DONE]\n\n")
				return false
			}

			var finalMsg string
			// Nếu data đã là JSON (từ Redis hoặc ProcessMessageWithDetection)
			if strings.HasPrefix(data, "{") {
				finalMsg = data
			} else if strings.HasPrefix(data, "data: ") {
				// Trường hợp Service gửi kèm prefix "data: "
				finalMsg = strings.TrimPrefix(data, "data: ")
			} else {
				// Text thô -> Bọc JSON chuẩn role assistant
				msg := map[string]string{"content": data, "role": "assistant"}
				b, _ := json.Marshal(msg)
				finalMsg = string(b)
			}

			// Gửi đúng format SSE: data: <json>\n\n
			fmt.Fprintf(w, "data: %s\n\n", strings.TrimSpace(finalMsg))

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
	// from context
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
	// 1. Lấy studentID từ Param (nếu Admin xem) hoặc từ Token (nếu Student xem)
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

	// 2. Lấy query params phân trang
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))

	// 3. Gọi Service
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

// GetChatHistoryHandler - Lấy tin nhắn trong 1 session (hỗ trợ cuộn lên tải thêm)
func (h *Handler) GetChatHistoryHandler(c *gin.Context) {
	sessionIDStr := c.Param("session_id")
	sessionID, _ := strconv.Atoi(sessionIDStr)

	// last_id là ID của tin nhắn CŨ NHẤT hiện đang hiển thị trên màn hình
	lastID, _ := strconv.Atoi(c.Query("last_id"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	// Gọi Service lấy tin nhắn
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
