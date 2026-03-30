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

type CreateSemesterInput struct {
	AcademicYear string `json:"academic_year" binding:"required"`
	Term         int    `json:"term" binding:"required,min=1,max=2"`
	// Cho phép gửi string từ frontend, service sẽ parse sau
	StartDate string `json:"start_date"`
	EndDate   string `json:"end_date"`
}

type SemesterResponse struct {
	ID           uint      `json:"id"`
	Year         string    `json:"academic_year"` // Tên cột trong DB là academic_year
	Term         int       `json:"term"`
	SemesterName string    `json:"semester_name"` // Hiển thị: "2025-2026 - Kỳ 1"
	IsActive     bool      `json:"is_active"`
	StartDate    time.Time `json:"start_date"`
	EndDate      time.Time `json:"end_date"`
}

func ToSemesterResponse(s models.Semester) SemesterResponse {
	return SemesterResponse{
		ID:           s.ID,
		Year:         s.AcademicYear,
		Term:         s.Term,
		SemesterName: fmt.Sprintf("%s - Kỳ %d", s.AcademicYear, s.Term),
		IsActive:     s.IsActive,
		StartDate:    s.StartDate,
		EndDate:      s.EndDate,
	}
}

func ToStudentListResponse(c models.User) StudentListResponse {
	resp := StudentListResponse{
		ID:       c.ID,
		Username: c.Username,
		Fullname: c.FullName,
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
		resp.TeacherName = c.Teacher.FullName
	} else {
		resp.TeacherName = "Chưa phân công"
	}

	// Kiểm tra pointer Semester từ GORM Preload
	if c.Semester != nil {
		resp.SemesterName = fmt.Sprintf("%s - Kỳ %d", c.Semester.AcademicYear, c.Semester.Term)
		resp.IsActive = c.Semester.IsActive
	} else {
		resp.SemesterName = "N/A"
	}

	return resp
}
