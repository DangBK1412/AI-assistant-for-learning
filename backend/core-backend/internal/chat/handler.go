package chat

import (
	"fmt"
	"net/http"
	"path/filepath"
	"strconv"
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

// func (h *Handler) Solve(c *gin.Context) {
// 	var req MathRequest
// 	if err := c.ShouldBindJSON(&req); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
// 		return
// 	}

// 	ctx, cancel := context.WithTimeout(c.Request.Context(), 30*time.Second)
// 	defer cancel()

// 	jsonData, err := json.Marshal(req)
// 	if err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
// 		return
// 	}

// 	httpReq, err := http.NewRequestWithContext(
// 		ctx, "POST",
// 		h.AIServiceURL+"/solve",
// 		bytes.NewBuffer(jsonData),
// 	)

// 	if err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create request to AI Service"})
// 		return
// 	}

// 	httpReq.Header.Set("Content-Type", "application/json")

// 	// Send request to Python AI Service
// 	// resp, err := h.svc.HTTPClient.Do(httpReq)

// 	if err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "AI Service is unreachable or timed out"})
// 		return
// 	}
// 	defer resp.Body.Close() // defer is a wait to avoid memory leak

// 	// Read response from AI Service
// 	var aiResult map[string]interface{}
// 	if err := json.NewDecoder(resp.Body).Decode(&aiResult); err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Invalid response from AI Service"})
// 		return
// 	}

// 	// return the result to client
// 	c.JSON(http.StatusOK, gin.H{
// 		"source":  "Go Backend",
// 		"ai_data": aiResult,
// 	})
// }

// func (h *Handler) HealthCheck(c *gin.Context) {
// 	c.JSON(
// 		http.StatusOK,
// 		gin.H{"status": "healthy"},
// 	)
// }

// // private endpoint
// func CallAI(payload []byte) ([]byte, error) {
// 	req, _ := http.NewRequest(
// 		"POST",
// 		"http://ai-service:8000/v1/chat/completions",
// 		bytes.NewBuffer(payload),
// 	)

// 	req.Header.Set("Content-Type", "application/json")
// 	req.Header.Set(
// 		"X-Internal-Service-Key",
// 		os.Getenv("AI_INTERNAL_SERVICE_KEY"),
// 	)

// 	client := &http.Client{Timeout: 30 * time.Second}
// 	resp, err := client.Do(req)
// 	if err != nil {
// 		return nil, err
// 	}
// 	defer resp.Body.Close()

// 	return io.ReadAll(resp.Body)
// }

// // public endpoint
// func ChatHandler(w http.ResponseWriter, r *http.Request) {
// 	body, _ := io.ReadAll(r.Body)

// 	aiResp, err := CallAI(body)
// 	if err != nil {
// 		http.Error(w, "AI service error", 500)
// 		return
// 	}

// 	w.Header().Set("Content-Type", "application/json")
// 	w.Write(aiResp)
// }

func (h *Handler) SolveMock(c *gin.Context) {
	// 1. Vẫn bind JSON để đảm bảo request gửi lên đúng cấu trúc
	var req struct {
		Message string `json:"message"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Dữ liệu không hợp lệ"})
		return
	}

	// 2. Giả lập độ trễ của AI (ví dụ 1 giây)
	time.Sleep(1 * time.Second)

	// 3. Trả về dữ liệu Mock chuẩn format Latex
	c.JSON(http.StatusOK, gin.H{
		"detected_text": fmt.Sprintf("Câu hỏi của bạn: %s", req.Message),
		"solution":      "Dựa trên yêu cầu, đây là lời giải cho phương trình bậc hai $ax^2 + bx + c = 0$.",
		"steps": []gin.H{
			{
				"title":   "Bước 1: Xác định hệ số",
				"content": "Giả sử ta có phương trình $x^2 - 5x + 6 = 0$. Các hệ số là $a=1, b=-5, c=6$.",
			},
			{
				"title":   "Bước 2: Tính biệt thức Delta",
				"content": "Công thức: $\\Delta = b^2 - 4ac$.",
				"formula": "\\Delta = (-5)^2 - 4 \\cdot 1 \\cdot 6 = 1",
			},
			{
				"title":   "Bước 3: Kết luận nghiệm",
				"content": "Vì $\\Delta > 0$, phương trình có hai nghiệm phân biệt.",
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
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Không tìm thấy userID trong context"})
		return
	}
	studentID := val.(uint)

	// mock data
	classID := 1

	var input struct {
		Content string `json:"content" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "message required"})
		return
	}

	aiMsg, err := h.svc.ProcessMessage(uint(sessionID), studentID, uint(classID), input.Content)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "System error"})
		return
	}

	c.JSON(http.StatusOK, aiMsg)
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
	// 1. Lấy file từ request
	file, header, err := c.Request.FormFile("image")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Không tìm thấy file ảnh"})
		return
	}
	defer file.Close()

	// 2. Tạo tên file duy nhất để tránh trùng lặp
	filename := fmt.Sprintf("%d-%s", time.Now().Unix(), header.Filename)
	savePath := filepath.Join("./uploads", filename)

	// 3. Lưu file vào ổ đĩa (Server)
	if err := c.SaveUploadedFile(header, savePath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Không thể lưu file"})
		return
	}

	// 4. Giả lập AI xử lý (Mock OCR & Math Solving)
	// Thực tế chỗ này sẽ gọi Gemini API hoặc Tesseract
	mockAIResponse := gin.H{
		"image_url":     fmt.Sprintf("/uploads/%s", filename),
		"detected_text": "Giải phương trình $x^2 - 5x + 6 = 0$",
		"solution":      "Phương trình có hai nghiệm: $x_1 = 2, x_2 = 3$",
		"steps": []gin.H{
			{"title": "Phân tích", "content": "Ta có $a=1, b=-5, c=6$"},
			{"title": "Tính Delta", "content": "$\\Delta = (-5)^2 - 4.1.6 = 1$"},
		},
	}

	c.JSON(http.StatusOK, mockAIResponse)
}
