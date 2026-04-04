package learningresource

import (
	"mime/multipart"
	"time"

	"github.com/DangBK1412/backend/core-backend/internal/models"
)

type UploadDocument struct {
	File       multipart.File `form:"file" binding:"required"`
	FileHeader *multipart.FileHeader
	UserID     uint
	Role       string
	Title      string
	GradeLevel uint  `form:"grade_level"`
	ClassID    *uint `form:"class_id"`
}

type ResourceFilterDTO struct {
	GradeID  int `form:"grade_level"` // 6, 7, 8, 9
	Page     int `form:"page"`        // current page
	PageSize int `form:"page_size"`   // items per page
}

type ResourceItemDTO struct {
	ID         uint      `json:"id"`
	Title      string    `json:"title"`
	FileName   string    `json:"file_name"`
	FilePath   string    `json:"file_path"`
	GradeLevel int       `json:"grade_level"`
	Subject    string    `json:"subject"`
	CreatedAt  time.Time `json:"created_at"`
}

// Output data from KnowledgeBase
type KnowledgeBase struct {
	ID         uint
	Title      string
	DocumentID uint
	Document   models.Document `gorm:"foreignKey:DocumentID"` // relate to Document table
	GradeLevel int
	Subject    string
}
