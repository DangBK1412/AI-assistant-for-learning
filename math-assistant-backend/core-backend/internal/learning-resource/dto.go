package learningresource

import (
	"mime/multipart"
	"time"

	"github.com/DangBK1412/math-assistant-backend/core-backend/internal/models"
)

type UploadDocument struct {
	File       multipart.File
	FileHeader *multipart.FileHeader
	UserID     uint
	Role       string
	Title      string
	GradeLevel int
	ClassID    uint
	Subject    string
}

// Tham số gửi lên từ Frontend
type ResourceFilterDTO struct {
    GradeID   int    `form:"grade_level"` // 6, 7, 8, 9
    Subject   string `form:"subject"`     // Toán, Lý...
    Page      int    `form:"page"`        // Trang hiện tại
    PageSize  int    `form:"page_size"`   // Số lượng item mỗi trang
}

// Dữ liệu trả về cho Frontend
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