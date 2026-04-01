package feedback

import (
	"net/http"
	"strconv"

	"github.com/DangBK1412/backend/core-backend/internal/models"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	svc FeedbackService
}

func NewHandler(svc FeedbackService) *Handler {
	return &Handler{svc: svc}
}

// POST /feedbacks
// Gửi feedback mới cho một tin nhắn AI
func (h *Handler) SubmitFeedback(c *gin.Context) {
	var input CreateFeedbackDTO
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Dữ liệu không hợp lệ: " + err.Error()})
		return
	}

	// Lấy UserID từ context (đã qua middleware Auth)
	val, exists := c.Get("userID")
	var userID *uint
	if exists {
		id := val.(uint)
		userID = &id
	}

	feedback := &models.AIFeedback{
		UserID:           userID,
		MessageID:        input.MessageID,
		FeedbackCategory: input.FeedbackCategory,
		Rating:           input.Rating,
		Comment:          input.Comment,
	}

	if err := h.svc.SubmitFeedback(feedback); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Không thể gửi feedback: " + err.Error()})
		return
	}

	c.JSON(http.StatusCreated, feedback)
}

// GET /feedbacks/:id
// Lấy chi tiết một feedback
func (h *Handler) GetFeedback(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID không hợp lệ"})
		return
	}

	fb, err := h.svc.GetFeedback(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Không tìm thấy feedback"})
		return
	}

	c.JSON(http.StatusOK, fb)
}

// PATCH /feedbacks/:id/review
// (Admin/Teacher) Review và cập nhật trạng thái feedback
func (h *Handler) ReviewFeedback(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID không hợp lệ"})
		return
	}

	var input ReviewFeedbackDTO
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Dữ liệu không hợp lệ"})
		return
	}

	// Lấy ID người review từ context
	val, _ := c.Get("userID")
	reviewerID := val.(uint)

	if err := h.svc.ReviewFeedback(uint(id), reviewerID, input.Status, input.Note); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Cập nhật review thất bại: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Đã cập nhật trạng thái review"})
}

// GET /messages/:id/feedbacks
// Lấy danh sách feedback của một tin nhắn cụ thể
func (h *Handler) GetMessageFeedbacks(c *gin.Context) {
	msgIDParam := c.Param("id")
	msgID, err := strconv.Atoi(msgIDParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Message ID không hợp lệ"})
		return
	}

	feedbacks, err := h.svc.GetMessageFeedbacks(uint(msgID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Lỗi lấy danh sách feedback"})
		return
	}

	c.JSON(http.StatusOK, feedbacks)
}

// GET /feedbacks?page=1&pageSize=10&status=pending
func (h *Handler) GetAllFeedbacks(c *gin.Context) {
	// 1. Lấy và parse các tham số phân trang
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))
	status := c.Query("status") // Ví dụ: "pending", "applied"

	// 2. Gọi service
	feedbacks, total, err := h.svc.GetFeedbacks(page, pageSize, status)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Lỗi lấy danh sách feedback"})
		return
	}

	// 3. Trả về format chuẩn phân trang
	c.JSON(http.StatusOK, gin.H{
		"data": feedbacks,
		"pagination": gin.H{
			"total":    total,
			"page":     page,
			"pageSize": pageSize,
		},
	})
}
