package aitask

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/DangBK1412/backend/core-backend/internal/chat"
	"github.com/DangBK1412/backend/core-backend/internal/models"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	service AITasksService
}

func NewHandler(svc AITasksService) *Handler {
	return &Handler{service: svc}
}

// GET /api/v1/ai/topic-context/:id
func (h *Handler) GetTopicContext(c *gin.Context) {
	idStr := c.Param("id")

	context, err := h.service.GetReportService().GetTopicContext(idStr)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Topic not found"})
		return
	}

	c.JSON(http.StatusOK, context)
}

// POST /api/v1/ai/trigger-generate
func (h *Handler) TriggerGenerate(c *gin.Context) {
	topicID, _ := strconv.Atoi(c.Query("topic_id"))
	difficulty := c.DefaultQuery("difficulty", "medium")

	if err := h.service.RequestGenerate(uint(topicID), difficulty); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusAccepted, gin.H{"message": "Task queued"})
}

// POST /api/v1/ai/callback-save
func (h *Handler) AICallbackSave(c *gin.Context) {
	var payload struct {
		SessionID   uint   `json:"session_id"`
		TopicID     uint   `json:"topic_id"`
		UserContent string `json:"user_content"`
		Content     string `json:"content"`
		Solution    string `json:"solution"`
		Difficulty  string `json:"difficulty"`
		IsFinal     bool   `json:"is_final_gen"`
	}

	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Dữ liệu không hợp lệ"})
		return
	}

	var newMsgID, newQuestID uint

	chatSvc := h.service.GetChatService()
	chatRepo := chatSvc.GetRepo()

	// Chạy Transaction
	err := chatRepo.WithTransaction(func(txRepo chat.ChatRepository) error {
		type GenericRepo interface {
			Create(value interface{}) error
			SaveMessage(m *models.Message) error
		}

		gRepo, ok := txRepo.(GenericRepo)
		if !ok {
			return fmt.Errorf("repository implementation does not support GenericRepo operations")
		}

		userMsg := models.Message{
			SessionID:  payload.SessionID,
			SenderRole: "user",
			Content:    payload.UserContent,
		}
		if err := gRepo.SaveMessage(&userMsg); err != nil {
			return fmt.Errorf("lưu tin nhắn user thất bại: %w", err)
		}

		question := models.Question{
			TopicID:    payload.TopicID,
			Content:    payload.Content,
			Solution:   payload.Solution,
			Difficulty: payload.Difficulty,
		}
		if err := gRepo.Create(&question); err != nil {
			return fmt.Errorf("lưu câu hỏi thất bại: %w", err)
		}

		aiMsg := models.Message{
			SessionID:  payload.SessionID,
			SenderRole: "assistant",
			Content:    payload.Content,
		}
		if err := gRepo.SaveMessage(&aiMsg); err != nil {
			return fmt.Errorf("lưu phản hồi AI thất bại: %w", err)
		}

		newMsgID = aiMsg.ID
		newQuestID = question.ID
		return nil
	})

	if err != nil {
		fmt.Printf("[AICallbackSave Error]: %v\n", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Không thể hoàn tất lưu trữ bài tập"})
		return
	}

	if chatSvc.GetHub() != nil {
		notifyMsg := models.Message{
			ID:         newMsgID,
			SessionID:  payload.SessionID,
			SenderRole: "assistant",
			Content:    payload.Content,
		}
		chatSvc.GetHub().Notify(payload.SessionID, notifyMsg)
	}

	c.JSON(http.StatusOK, gin.H{
		"status":      "success",
		"message_id":  newMsgID,
		"question_id": newQuestID,
	})
}

// GET /api/v1/ai/config?class_id=1
func (h *Handler) GetConfig(c *gin.Context) {
	// Giả sử bạn lấy studentID từ Middleware Auth
	studentID := c.GetUint("userID")

	var classIDPtr uint
	if val, err := strconv.Atoi(c.Query("class_id")); err == nil {
		classIDPtr = uint(val)
	}

	config, err := h.service.GetEffectiveConfig(studentID, classIDPtr)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Không thể lấy cấu hình"})
		return
	}
	c.JSON(http.StatusOK, config)
}

// POST /api/v1/ai/class-config
func (h *Handler) UpdateClassConfig(c *gin.Context) {
	// Lấy thông tin từ Middleware Auth (Phải là Teacher hoặc Admin)
	userRole := c.GetString("userRole")
	teacherID := c.GetUint("userID")

	if userRole != "teacher" && userRole != "admin" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Chỉ giảng viên mới có quyền cập nhật cấu hình lớp"})
		return
	}

	var payload struct {
		ClassID         uint `json:"class_id" binding:"required"`
		DetailLevel     int  `json:"detail_level"`
		PromptFrequency int  `json:"prompt_frequency"`
		DifficultyLevel int  `json:"difficulty_level"`
	}

	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Dữ liệu không hợp lệ"})
		return
	}

	config := &models.AIConfig{
		ClassID:         &payload.ClassID,
		DetailLevel:     payload.DetailLevel,
		PromptFrequency: payload.PromptFrequency,
		DifficultyLevel: payload.DifficultyLevel,
		StudentID:       0, // Đánh dấu đây là cấu hình cấp độ lớp
	}

	if err := h.service.UpdateClassConfig(teacherID, config); err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Đã cập nhật phương pháp giảng dạy cho lớp"})
}
