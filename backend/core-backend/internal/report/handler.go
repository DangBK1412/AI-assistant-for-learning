package report

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service ReportService
}

func NewHandler(service ReportService) *Handler {
	return &Handler{service: service}
}

// GET reports/topics/:id?class_id=123
func (h *Handler) GetTopicReport(c *gin.Context) {
	topicIDParam := c.Param("id")
	topicID, err := strconv.ParseUint(topicIDParam, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid topic id"})
		return
	}

	classIDParam := c.Query("class_id")
	if classIDParam == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Class ID missing"})
		return
	}

	classID, err := strconv.ParseUint(classIDParam, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid Class ID"})
		return
	}

	report, err := h.service.GetTopicReport(uint(topicID), uint(classID))
	if err != nil {
		fmt.Printf("Error generating report: %v\n", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Can't generate report for now"})
		return
	}

	c.JSON(http.StatusOK, report)
}
