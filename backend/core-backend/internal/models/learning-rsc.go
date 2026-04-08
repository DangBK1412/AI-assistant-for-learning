package models

import (
	"time"

)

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