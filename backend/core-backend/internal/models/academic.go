package models

import (
	"time"
)

type Semester struct {
	ID           uint      `gorm:"primaryKey"`
	AcademicYear string    `gorm:"column:academic_year" json:"academic_year"` // 2025-2026
	Term         int       `gorm:"column:term"`                               // 1, 2
	IsActive     bool      `gorm:"column:is_active;default:true" json:"is_active"`
	StartDate    time.Time `gorm:"column:start_date" json:"start_date"`
	EndDate      time.Time `gorm:"column:end_date" json:"end_date"`
	CreatedAt    time.Time `gorm:"default:CURRENT_TIMESTAMP"`
	UpdatedAt    time.Time `gorm:"default:CURRENT_TIMESTAMP"`
}

type Class struct {
	ID         uint   `gorm:"primaryKey"`
	ClassName  string `gorm:"type:varchar(50);not null"`
	GradeLevel uint   `gorm:"column:grade_level"`

	TeacherID *uint `gorm:"column:teacher_id;index"`
	Teacher   *User `gorm:"foreignKey:TeacherID;constraint:OnDelete:SET NULL"`

	SemesterID uint      `gorm:"column:semester_id;not null"`
	Semester   *Semester `gorm:"foreignKey:SemesterID;constraint:OnDelete:CASCADE"`

	CreatedAt time.Time `gorm:"default:CURRENT_TIMESTAMP"`
	UpdatedAt time.Time `gorm:"default:CURRENT_TIMESTAMP"`
}

type ClassEnrollment struct {
	ID        uint  `gorm:"primaryKey"`
	StudentID uint  `gorm:"not null;index"`
	Student   *User `gorm:"foreignKey:StudentID;constraint:OnDelete:CASCADE"`

	ClassID uint   `gorm:"not null;index"`
	Class   *Class `gorm:"foreignKey:ClassID;constraint:OnDelete:CASCADE"`

	EnrolledAt time.Time `gorm:"column:enrolled_at;default:CURRENT_TIMESTAMP"`
	CreatedAt  time.Time `gorm:"-"`
	UpdatedAt  time.Time `gorm:"-"`
}

func (Semester) TableName() string        { return "semesters" }
func (Class) TableName() string           { return "classes" }
func (ClassEnrollment) TableName() string { return "class_enrollments" }
