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
		// Nếu không tìm thấy topic, trả về 404 để Python không sinh câu hỏi sai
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
		// Định nghĩa interface nội bộ để sử dụng hàm Create của GORM
		type GenericRepo interface {
			Create(value interface{}) error
			SaveMessage(m *models.Message) error
		}

		// Ép kiểu an toàn để tránh Panic
		gRepo, ok := txRepo.(GenericRepo)
		if !ok {
			return fmt.Errorf("repository implementation does not support GenericRepo operations")
		}

		// 1. LƯU TIN NHẮN USER (Yêu cầu của học sinh)
		userMsg := models.Message{
			SessionID:  payload.SessionID,
			SenderRole: "user",
			Content:    payload.UserContent,
		}
		if err := gRepo.SaveMessage(&userMsg); err != nil {
			return fmt.Errorf("lưu tin nhắn user thất bại: %w", err)
		}

		// 2. LƯU CÂU HỎI VÀO NGÂN HÀNG
		question := models.Question{
			TopicID:    payload.TopicID,
			Content:    payload.Content,
			Solution:   payload.Solution,
			Difficulty: payload.Difficulty,
		}
		if err := gRepo.Create(&question); err != nil {
			return fmt.Errorf("lưu câu hỏi thất bại: %w", err)
		}

		// 3. LƯU TIN NHẮN ASSISTANT (Đề bài hiển thị)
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
		// Log lỗi chi tiết để debug
		fmt.Printf("[AICallbackSave Error]: %v\n", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Không thể hoàn tất lưu trữ bài tập"})
		return
	}

	// 4. THÔNG BÁO REAL-TIME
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
