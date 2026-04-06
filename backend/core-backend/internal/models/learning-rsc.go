package models

import (
	"time"

)

// type KnowledgeBase struct {
// 	ID              uint      `gorm:"primaryKey" json:"id"`
// 	Title           string    `gorm:"size:255;not null" json:"title"`
// 	ContentText     string    `gorm:"type:text" json:"content_text"`
// 	GradeLevel      int       `gorm:"column:grade_level" json:"grade_level"`
// 	SubjectCategory string    `gorm:"column:subject_category" json:"subject_category"`
// 	DocumentID      uint      `gorm:"column:document_id" json:"document_id"`
// 	Document        Document  `gorm:"foreignKey:DocumentID" json:"document"`
// 	AdminID         uint      `gorm:"column:admin_id" json:"admin_id"`
// 	CreatedAt       time.Time `json:"created_at"`
// 	UpdatedAt       time.Time `json:"updated_at"`
// }

// teacher create resource for class, might link to knowledge base or be custom content
// type TeacherResource struct {
// 	ID              uint `gorm:"primaryKey"`
// 	TeacherID       uint
// 	ClassID         uint
// 	Title           string         `gorm:"size:255;not null"`
// 	ContentMetadata datatypes.JSON `gorm:"type:jsonb"`
// 	DocumentID      uint
// 	Document        Document `gorm:"foreignKey:DocumentID"`
// 	IsActive        bool     `gorm:"default:true"`
// 	CreatedAt       time.Time
// 	UpdatedAt       time.Time
// }

type Document struct {
	ID               uint      `gorm:"primaryKey" json:"id"`
	FileName         string    `gorm:"size:255;not null" json:"file_name"`
	Title            string    `gorm:"column:title" json:"title"`
	FilePath         string    `gorm:"type:text;not null" json:"file_path"`
	FileSize         int64     `json:"file_size"`
	MimeType         string    `gorm:"size:100" json:"mime_type"`
	UploadedBy       uint      `gorm:"column:uploaded_by" json:"uploaded_by"`
	ClassID          *uint     `gorm:"column:class_id" json:"class_id,omitempty"`
	GradeLevel       uint      `gorm:"column:grade_level" json:"grade_level"`
	ProcessingStatus string    `gorm:"default:pending" json:"processing_status"` // should change to struct of status instead of string
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// func (KnowledgeBase) TableName() string {
// 	return "knowledge_base"
// }

// func (TeacherResource) TableName() string {
// 	return "teacher_resources"
// }
