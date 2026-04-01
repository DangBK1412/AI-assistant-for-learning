package chat

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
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
	classID := 1

	var input struct {
		Content string `json:"content" binding:"required"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "message required"})
		return
	}

	c.Writer.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	c.Writer.Header().Set("Cache-Control", "no-cache")
	c.Writer.Header().Set("Connection", "keep-alive")
	c.Writer.Header().Set("Transfer-Encoding", "chunked")
	// Quan trọng khi chạy trên GCP/Nginx: Chặn việc đệm dữ liệu (buffering)
	c.Writer.Header().Set("X-Accel-Buffering", "no")

	dataChan := make(chan string, 10)
	errChan := make(chan error, 1)

	go func() {
		defer close(dataChan)
		if err := h.svc.ProcessMessageStream(uint(sessionID), studentID, uint(classID), input.Content, dataChan); err != nil {
			errChan <- err
		}
	}()

	c.Stream(func(w io.Writer) bool {
		select {
		case data, ok := <-dataChan:
			if !ok {
				// Kết thúc stream chuẩn
				fmt.Fprintf(w, "data: [DONE]\n\n")
				if flusher, ok := w.(http.Flusher); ok {
					flusher.Flush()
				}
				return false
			}
			cleanData := strings.ReplaceAll(data, "\n$", " $")
			cleanData = strings.ReplaceAll(cleanData, "$\n", "$ ")

			// Gửi prefix chuẩn của Server-Sent Events
			fmt.Fprint(w, "data: ")

			// Dùng json.NewEncoder để ghi thẳng vào writer:
			// 1. Tự động xử lý UTF-8 cực kỳ an toàn (Hết lỗi font)
			// 2. SetEscapeHTML(false) để giữ nguyên các ký hiệu toán học như <, >, &
			enc := json.NewEncoder(w)
			enc.SetEscapeHTML(false)

			msg := map[string]string{"content": cleanData}
			if err := enc.Encode(msg); err != nil {
				return false
			}

			// Encoder.Encode đã bao gồm một dấu \n, SSE cần thêm một cái nữa \n\n
			fmt.Fprint(w, "\n")

			if flusher, ok := w.(http.Flusher); ok {
				flusher.Flush()
			}
			return true

		case err := <-errChan:
			log.Printf("Streaming Error: %v", err)
			fmt.Fprintf(w, "data: {\"error\": \"Internal Server Error\"}\n\n")
			if flusher, ok := w.(http.Flusher); ok {
				flusher.Flush()
			}
			return false

		case <-c.Request.Context().Done():
			// Ngắt kết nối khi User tắt trình duyệt hoặc chuyển trang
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

	// Lưu ý: Repository trả về mảng DESC (mới -> cũ) để dễ query ID < lastID
	// Nếu Frontend muốn hiển thị từ trên xuống dưới, bạn có thể đảo ngược mảng ở đây
	// hoặc để Frontend tự xử lý bằng flex-direction: column-reverse

	c.JSON(http.StatusOK, gin.H{
		"data":     messages,
		"has_more": len(messages) == pageSize, // Nếu trả về đủ pageSize thì khả năng vẫn còn tin nhắn cũ
	})
}
