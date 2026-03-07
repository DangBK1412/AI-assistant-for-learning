package models

import (
	"time"

	"gorm.io/datatypes"
)

type KnowledgeBase struct {
	ID              uint     `gorm:"primaryKey"`
	Title           string   `gorm:"size:255;not null"` // Tên bài học
	ContentText     string   `gorm:"type:text"`
	GradeLevel      int      `gorm:"column:grade_level"`      // Lọc lớp: 6, 7, 8, 9
	SubjectCategory string   `gorm:"column:subject_category"` // Môn học
	DocumentID      uint     `gorm:"column:document_id"`
	Document        Document `gorm:"foreignKey:DocumentID"` // Link sang bảng file
	AdminID         uint     `gorm:"column:admin_id"`
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// teacher create resource for class, might link to knowledge base or be custom content
type TeacherResource struct {
	ID              uint `gorm:"primaryKey"`
	TeacherID       uint
	ClassID         uint
	Title           string         `gorm:"size:255;not null"`
	ContentMetadata datatypes.JSON `gorm:"type:jsonb"`
	DocumentID      uint
	Document        Document `gorm:"foreignKey:DocumentID"`
	IsActive        bool     `gorm:"default:true"`
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

type Document struct {
	ID         uint   `gorm:"primaryKey"`
	FileName   string `gorm:"size:255;not null"`
	FilePath   string `gorm:"type:text;not null"`
	FileSize   int64
	MimeType   string `gorm:"size:100"`
	UploadedBy uint   `gorm:"column:uploaded_by"`
	CreatedAt  time.Time
	UpdatedAt  time.Time
}
