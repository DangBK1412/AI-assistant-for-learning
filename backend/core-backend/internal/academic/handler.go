package academic

import (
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
		c.JSON(400, gin.H{"error": "Invalid classroom ID"})
		return
	}

	classroomID := uint(val)

	classroom, err := h.svc.GetClassroomByID(uint(classroomID))
	if err != nil {
		c.JSON(404, gin.H{"error": "Classroom not found"})
		return
	}
	c.JSON(200, classroom)
}

// POST /academic/classrooms
func (h *Handler) CreateClassroom(c *gin.Context) {
	var classroom models.Class
	if err := c.ShouldBindJSON(&classroom); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	err := h.svc.CreateClassroom(&classroom)
	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to create classroom"})
		return
	}
	c.JSON(201, gin.H{"success": "Classroom Created"})
}

// POST /academic/semesters
func (h *Handler) CreateSemester(c *gin.Context) {
	var semester models.Semester
	if err := c.ShouldBindJSON(&semester); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	err := h.svc.CreateSemester(&semester)
	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to create semester"})
		return
	}
	c.JSON(201, gin.H{"success": "Semester Created"})
}

// test endpoint to assign student to class
// func (h *Handler) AssignStudentToClass(c *gin.Context) {
// 	var req AssignStudentToClassRequest
// 	if err := c.ShouldBindJSON(&req); err != nil {
// 		c.JSON(400, gin.H{"error": err.Error()})
// 		return
// 	}
// 	err := h.svc.AssignStudentToClass(req.StudentID, req.ClassID)
// 	if err != nil {
// 		c.JSON(500, gin.H{"error": "Failed to assign student to class: " + err.Error()})
// 		return
// 	}
// }
