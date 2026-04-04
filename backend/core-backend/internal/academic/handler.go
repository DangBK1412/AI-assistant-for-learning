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

// POST /api/v1/academic/classrooms
func (h *Handler) CreateClassroom(c *gin.Context) {
	var input CreateClassroomInput

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Dữ liệu không hợp lệ: " + err.Error()})
		return
	}

	uid, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Không tìm thấy thông tin xác thực"})
		return
	}

	teacherID := uid.(uint)

	classroom := models.Class{
		ClassName:  input.ClassName,
		GradeLevel: input.GradeLevel,
		TeacherID:  &teacherID,
	}

	if err := h.svc.CreateClassroom(&classroom); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Tạo lớp học thành công",
		"data": gin.H{
			"id":        classroom.ID,
			"className": classroom.ClassName,
		},
	})
}

// POST /academic/semesters
func (h *Handler) CreateSemester(c *gin.Context) {
	var input CreateSemesterInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.Error(err)
		c.AbortWithStatus(http.StatusBadRequest)
		return
	}

	semester := models.Semester{
		AcademicYear: input.AcademicYear, // Map "AcademicYear" của DTO vào "Year" của Model
		Term:         input.Term,
		IsActive:     true,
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

// GET /academic/teacher/classes
func (h *Handler) GetMyClasses(c *gin.Context) {
	teacherID := c.GetUint("userID")

	// Parse query params
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))
	semesterID, _ := strconv.ParseUint(c.Query("semester_id"), 10, 32)

	classes, total, err := h.svc.GetTeacherClasses(teacherID, page, pageSize, uint(semesterID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Không thể lấy danh sách lớp học"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":     classes,
		"total":    total,
		"page":     page,
		"pageSize": pageSize,
	})
}

// GET /academic/classrooms/:id/students
// EXAMPLE: /academic/classrooms/1/students?page=1&pageSize=10
func (h *Handler) GetStudentsInClass(c *gin.Context) {
	// 1. Parse Class ID từ URL
	classIDStr := c.Param("id")
	classID, err := strconv.ParseUint(classIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID lớp học không hợp lệ"})
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))

	students, total, err := h.svc.GetStudentsByClass(uint(classID), page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Không thể lấy danh sách học sinh"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":     students,
		"total":    total,
		"page":     page,
		"pageSize": pageSize,
	})
}

// GET /academic/active-semester
func (h *Handler) GetCurrentSemester(c *gin.Context) {
	semester, err := h.svc.GetCurrentSemester()

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Không thể lấy thông tin học kỳ hiện tại",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, semester)
}

// GET /academic/students/:id/info
func (h *Handler) GetStudentAcademicInfo(c *gin.Context) {
	// 1. Lấy StudentID từ Param
	studentIDStr := c.Param("id")
	studentID, err := strconv.ParseUint(studentIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID học sinh không hợp lệ"})
		return
	}

	// 2. Gọi Service để lấy ClassID
	classID, err := h.svc.GetClassIDByStudentID(uint(studentID))
	if err != nil {
		// Nếu không tìm thấy lớp, có thể trả về lỗi hoặc class_id = 0
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	// 3. Gọi Service để lấy GradeLevel (Tận dụng hàm cũ của bạn)
	gradeLevel, err := h.svc.GetStudentGradeByStudentID(uint(studentID))
	if err != nil {
		gradeLevel = 0 // Hoặc xử lý lỗi tùy bạn
	}

	// 4. Trả về kết quả
	c.JSON(http.StatusOK, gin.H{
		"student_id":  studentID,
		"class_id":    classID,
		"grade_level": gradeLevel,
	})
}
