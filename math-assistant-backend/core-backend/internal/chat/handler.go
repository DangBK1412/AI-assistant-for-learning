package chat

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type MathHandler struct {
	DB           *gorm.DB
	AIServiceURL string
	HTTPClient   *http.Client
}

// data structure for math request
type MathRequest struct {
	Expression string `json:"expression" binding:"required"`
}

func NewMathHandler(db *gorm.DB, aiURL string) *MathHandler {
	return &MathHandler{
		DB:           db,
		AIServiceURL: aiURL,
		HTTPClient: &http.Client{
			Timeout: time.Second * 30,
		},
	}
}

func (h *MathHandler) Solve(c *gin.Context) {
	var req MathRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 30*time.Second)
	defer cancel()

	jsonData, err := json.Marshal(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
		return
	}

	httpReq, err := http.NewRequestWithContext(
		ctx, "POST",
		h.AIServiceURL+"/solve",
		bytes.NewBuffer(jsonData),
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create request to AI Service"})
		return
	}

	httpReq.Header.Set("Content-Type", "application/json")

	// Send request to Python AI Service
	resp, err := h.HTTPClient.Do(httpReq)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "AI Service is unreachable or timed out"})
		return
	}
	defer resp.Body.Close() // defer is a wait to avoid memory leak

	// Read response from AI Service
	var aiResult map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&aiResult); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Invalid response from AI Service"})
		return
	}

	// return the result to client
	c.JSON(http.StatusOK, gin.H{
		"source":  "Go Backend",
		"ai_data": aiResult,
	})
}

func (h *MathHandler) HealthCheck(c *gin.Context) {
	c.JSON(
		http.StatusOK,
		gin.H{"status": "healthy"},
	)
}

// private endpoint
func CallAI(payload []byte) ([]byte, error) {
	req, _ := http.NewRequest(
		"POST",
		"http://ai-service:8000/v1/chat/completions",
		bytes.NewBuffer(payload),
	)

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(
		"X-Internal-Service-Key",
		os.Getenv("AI_INTERNAL_SERVICE_KEY"),
	)

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	return io.ReadAll(resp.Body)
}

// public endpoint
func ChatHandler(w http.ResponseWriter, r *http.Request) {
    body, _ := io.ReadAll(r.Body)

    aiResp, err := CallAI(body)
    if err != nil {
        http.Error(w, "AI service error", 500)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    w.Write(aiResp)
}