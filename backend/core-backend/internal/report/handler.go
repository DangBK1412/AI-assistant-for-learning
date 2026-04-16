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

// GET reports/hardest-topics?class_id=1&grade_level=9
func (h *Handler) GetHardestTopics(c *gin.Context) {
	var classIDPtr *uint
	var gradeLevelPtr *uint

	if cid := c.Query("class_id"); cid != "" {
		val, err := strconv.ParseUint(cid, 10, 32)
		if err == nil {
			uVal := uint(val)
			classIDPtr = &uVal
		}
	}

	if gl := c.Query("grade_level"); gl != "" {
		val, err := strconv.ParseUint(gl, 10, 32)
		if err == nil {
			uVal := uint(val)
			gradeLevelPtr = &uVal
		}
	}

	results, err := h.service.GetTopHardestTopics(classIDPtr, gradeLevelPtr)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to analyze hardest topics"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"filters": gin.H{
			"class_id":    classIDPtr,
			"grade_level": gradeLevelPtr,
		},
		"data": results,
	})
}

// GET reports/students/:student_id
func (h *Handler) GetStudentChart(c *gin.Context) {
	studentID, _ := strconv.ParseUint(c.Param("student_id"), 10, 32)

	chartData, err := h.service.GetStudentChart(uint(studentID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, chartData)
}
