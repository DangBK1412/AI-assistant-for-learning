package chat

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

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

func (h *Handler) SolveMock(c *gin.Context) {
	var req struct {
		Message string `json:"message"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Dữ liệu không hợp lệ"})
		return
	}

	time.Sleep(1 * time.Second)

	c.JSON(http.StatusOK, gin.H{
		"detected_text": fmt.Sprintf("Câu hỏi của bạn: %s", req.Message),
		"solution":      "Dựa trên yêu cầu, đây là lời giải cho phương trình bậc hai $ax^2 + bx + c = 0$.",
		"steps": []gin.H{
			{
				"title":   "Bước 1: Xác định hệ số",
				"content": "Giả sử ta có phương trình $x^2 - 5x + 6 = 0$. Các hệ số là $a=1, b=-5, c=6$.",
			},
			{
				"title": "Bước 2: Tính biệt thức Delta",
				// FIX: \Delta -> \\Delta
				"content": "Công thức: $\\Delta = b^2 - 4ac$.",
				"formula": "\\Delta = (-5)^2 - 4 \\cdot 1 \\cdot 6 = 1",
			},
			{
				"title": "Bước 3: Kết luận nghiệm",
				// FIX: \Delta -> \\Delta
				"content": "Vì $\\Delta > 0$, phương trình có hai nghiệm phân biệt.",
				// FIX: \frac, \pm, \sqrt, \Delta đều cần thêm dấu \ phía trước
				"formula": "x_{1,2} = \\frac{-b \\pm \\sqrt{\\Delta}}{2a} \\Rightarrow x_1=3, x_2=2",
			},
		},
	})
}

// POST /chat-sessions/:id
func (h *Handler) SendMessage(c *gin.Context) {
	sessionIDParam := c.Param("id")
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

	// --- PHẦN 2: THIẾT LẬP STREAM HEADERS ---
	c.Writer.Header().Set("Content-Type", "text/event-stream")
	c.Writer.Header().Set("Cache-Control", "no-cache")
	c.Writer.Header().Set("Connection", "keep-alive")
	c.Writer.Header().Set("Transfer-Encoding", "chunked")

	// Tạo channels để giao tiếp giữa goroutine xử lý và luồng stream
	dataChan := make(chan string, 10)
	errChan := make(chan error, 1)

	// Chạy Service trong một Goroutine tách biệt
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
				// Gửi thông báo kết thúc để Frontend biết
				fmt.Fprintf(w, "data: [DONE]\n\n")
				return false
			}
			// Ghi dữ liệu trực tiếp xuống kết nối HTTP
			fmt.Fprintf(w, "%s\n\n", strings.TrimSpace(data))
			return true

		case err := <-errChan:
			log.Printf("Streaming Error: %v", err)
			fmt.Fprintf(w, "data: {\"error\": \"Internal Server Error\"}\n\n")
			return false

		case <-c.Request.Context().Done():
			log.Println("Client closed connection")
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
		ClassID uint   `json:"class_id" binding:"required"`
		Title   string `json:"title"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ClassID missing"})
		return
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
