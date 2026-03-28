package academic

import (
	"fmt"
	"time"

	"github.com/DangBK1412/backend/core-backend/internal/models"
)

type AssignStudentToClassRequest struct {
	StudentID uint `json:"student_id" binding:"required"`
	ClassID   uint `json:"class_id" binding:"required"`
}

type CreateClassroomInput struct {
	ClassName  string `json:"className" binding:"required,min=2,max=50"`
	GradeLevel uint   `json:"gradeLevel" binding:"required,gte=6,lte=9"`
}

type StudentListResponse struct {
	ID       uint   `json:"id"`
	Username string `json:"username"`
	Fullname string `json:"full_name"`
	Email    string `json:"email"`
	Role     string `json:"role"` // 'admin', 'teacher', 'student'
	IsActive bool   `json:"is_active"`
}

type ClassResponse struct {
	ID         uint      `json:"id"`
	ClassName  string    `json:"class_name"`
	GradeLevel uint      `json:"grade_level"`
	CreatedAt  time.Time `json:"created_at"`

	// Thông tin giáo viên
	TeacherID   *uint  `json:"teacher_id,omitempty"`
	TeacherName string `json:"teacher_name"` // Đổi từ Teacher thành TeacherName

	// Thông tin học kỳ
	SemesterID   uint   `json:"semester_id"`
	SemesterName string `json:"semester_name"`
	IsActive     bool   `json:"is_active"`
}

func ToStudentListResponse(c models.User) StudentListResponse {
	resp := StudentListResponse{
		ID:       c.ID,
		Username: c.Username,
		Fullname: c.Fullname,
		Email:    c.Email,
		Role:     c.Role,
		IsActive: c.IsActive,
	}

	return resp
}

func ToClassResponse(c models.Class) ClassResponse {
	resp := ClassResponse{
		ID:         c.ID,
		ClassName:  c.ClassName,
		GradeLevel: c.GradeLevel,
		CreatedAt:  c.CreatedAt,
		SemesterID: c.SemesterID,
	}

	// Kiểm tra pointer Teacher từ GORM Preload
	if c.Teacher != nil {
		resp.TeacherID = c.TeacherID
		resp.TeacherName = c.Teacher.Fullname
	} else {
		resp.TeacherName = "Chưa phân công"
	}

	// Kiểm tra pointer Semester từ GORM Preload
	if c.Semester != nil {
		resp.SemesterName = fmt.Sprintf("%s - Kỳ %d", c.Semester.Year, c.Semester.Term)
		resp.IsActive = c.Semester.IsActive
	} else {
		resp.SemesterName = "N/A"
	}

	return resp
}
