package academic

import (
	"net/http"
	"strconv"

	"github.com/DangBK1412/backend/core-backend/internal/models"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	svc AcademicService
}

func NewHandler(svc AcademicService) *Handler {
	return &Handler{svc: svc}
}

// GET /academic/classrooms/:id
func (h *Handler) GetClassroomByID(c *gin.Context) {
	val, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.Error(err).SetMeta("Invalid classroom id")
		c.AbortWithStatus(http.StatusBadRequest)
		return
	}

	classroom, err := h.svc.GetClassroomByID(uint(val))
	if err != nil {
		c.Error(err)
		c.AbortWithStatus(http.StatusNotFound)
		return
	}
	c.JSON(http.StatusOK, classroom)
}

// POST /academic/classrooms
func (h *Handler) CreateClassroom(c *gin.Context) {
	var classroom models.Class
	if err := c.ShouldBindJSON(&classroom); err != nil {
		c.Error(err)
		c.AbortWithStatus(http.StatusBadRequest)
		return
	}

	if err := h.svc.CreateClassroom(&classroom); err != nil {
		c.Error(err)
		c.Abort() // Middleware sẽ tự bắt lỗi này và trả về 500
		return
	}
	c.JSON(http.StatusCreated, gin.H{"success": "Classroom Created"})
}

// POST /academic/semesters
func (h *Handler) CreateSemester(c *gin.Context) {
	var semester models.Semester
	if err := c.ShouldBindJSON(&semester); err != nil {
		c.Error(err)
		c.AbortWithStatus(http.StatusBadRequest)
		return
	}

	if err := h.svc.CreateSemester(&semester); err != nil {
		c.Error(err)
		c.Abort()
		return
	}
	c.JSON(http.StatusCreated, gin.H{"success": "Semester Created"})
}

// GET /academic/students/:id
func (h *Handler) GetStudentGradeByStudentID(c *gin.Context) {
	idStr := c.Param("id")
	val, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.Error(err)
		c.AbortWithStatus(http.StatusBadRequest)
		return
	}

	grade, err := h.svc.GetStudentGradeByStudentID(uint(val))
	if err != nil {
		c.Error(err)
		c.Abort()
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"student_id":  uint(val),
		"grade_level": grade,
	})
}