package models

import (
	"time"
)

type Semester struct {
	ID        uint      `gorm:"primaryKey"`
	Year      string    // 2025-2026
	Term      int       // 1, 2
	IsActive  bool      // is current semester
	StartDate time.Time `gorm:"column:start_date"`
	EndDate   time.Time `gorm:"column:end_date"`
	CreatedAt time.Time `gorm:"column:created_at"`
	UpdatedAt time.Time `gorm:"column:updated_at"`
}

type Classes struct {
	ID           uint      `gorm:"primaryKey;column:id"`
	ClassName    string    `gorm:"column:class_name;type:varchar(50);not null"`
	GradeLevel   int       `gorm:"column:grade_level"`      // Cần validate 6-9 ở tầng logic
	TeacherID    *uint     `gorm:"column:teacher_id;index"` // Dùng *uint vì SQL có ON DELETE SET NULL (có thể null)
	AcademicYear string    `gorm:"column:academic_year;type:varchar(20)"`
	CreatedAt    time.Time `gorm:"column:created_at;default:CURRENT_TIMESTAMP"`
	UpdatedAt    time.Time `gorm:"column:updated_at;default:CURRENT_TIMESTAMP"`
}

// type ClassEnrollment struct {
// 	ID        uint `gorm:"primaryKey"`
// 	StudentID uint `gorm:"index"`
// 	ClassID   uint `gorm:"index"`
// }

type ClassEnrollment struct {
	ID        uint `gorm:"primaryKey;column:id"`
	StudentID uint `gorm:"column:student_id;not null;index"`
	// Belongs To User (Student)
	Student *User `gorm:"foreignKey:StudentID;constraint:OnDelete:CASCADE"`

	ClassID uint `gorm:"column:class_id;not null;index"`
	// Belongs To Class
	Class *Classes `gorm:"foreignKey:ClassID;constraint:OnDelete:CASCADE"`

	EnrolledAt time.Time `gorm:"column:enrolled_at;default:CURRENT_TIMESTAMP"`
	CreatedAt  time.Time `gorm:"column:created_at;default:CURRENT_TIMESTAMP"`
	UpdatedAt  time.Time `gorm:"column:updated_at;default:CURRENT_TIMESTAMP"`
}

// func (Classes) TableName() string {
// 	// "Class" equal "classes" table in sql
// 	return "classes"
// }
