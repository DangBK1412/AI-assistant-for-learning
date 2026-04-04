package learningresource

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service ResourceService
}

func NewHandler(service ResourceService) *Handler {
	return &Handler{service: service}
}

// POST /learning-resources/files/uploads
func (h *Handler) Upload(c *gin.Context) {
	// 1. Lấy thông tin từ Middleware
	userID := c.GetUint("userID")
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	roleVal, exists := c.Get("role")
	role, ok := roleVal.(string)
	if !exists || !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Invalid user role"})
		return
	}

	// 2. Lấy các text fields TRƯỚC khi lấy File (Quy tắc an toàn cho multipart)
	title := c.PostForm("title")
	if title == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Title is required"})
		return
	}

	// Xử lý GradeLevel (Chuyển sang uint)
	gradeRaw := c.DefaultPostForm("grade_level", "0")
	gradeVal, err := strconv.ParseUint(gradeRaw, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid grade level format"})
		return
	}
	grade := uint(gradeVal)

	// Xử lý ClassID (Optional)
	var classIDPtr *uint
	classIDStr := c.PostForm("class_id")
	if classIDStr != "" && classIDStr != "0" {
		if val, err := strconv.ParseUint(classIDStr, 10, 32); err == nil {
			uVal := uint(val)
			classIDPtr = &uVal
		}
	}

	// 3. Lấy File SAU CÙNG
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "File is required or invalid"})
		return
	}
	defer file.Close()

	// 4. Đóng gói vào DTO
	dto := UploadDocument{
		File:       file,
		FileHeader: header,
		UserID:     userID,
		Role:       role,
		Title:      title,
		GradeLevel: grade,
		ClassID:    classIDPtr,
	}

	// 5. Gọi Service
	docID, err := h.service.Upload(dto, role)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":     "File uploaded successfully",
		"document_id": docID,
		"status":      "pending",
	})
}

// GET /learning-resources/files/:id/views
func (h *Handler) View(c *gin.Context) {
	idParam := c.Param("id")
	id, _ := strconv.Atoi(idParam)

	reader, doc, err := h.service.Read(uint(id))
	if err != nil {
		c.JSON(404, gin.H{"error": "Tài liệu không tồn tại"})
		return
	}
	defer reader.Close()

	// --- detect mime type ---
	ext := strings.ToLower(filepath.Ext(doc.FileName))
	contentType := ""

	// Ép kiểu dựa trên đuôi file để tránh Go nhận diện nhầm Office thành ZIP
	switch ext {
	case ".pdf":
		contentType = "application/pdf"
	case ".docx":
		contentType = "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
	case ".doc":
		contentType = "application/msword"
	case ".xlsx":
		contentType = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
	case ".xls":
		contentType = "application/vnd.ms-excel"
	case ".pptx":
		contentType = "application/vnd.openxmlformats-officedocument.presentationml.presentation"
	case ".png":
		contentType = "image/png"
	case ".jpg", ".jpeg":
		contentType = "image/jpeg"
	default:
		// fallback
		buffer := make([]byte, 512)
		n, _ := reader.Read(buffer)
		contentType = http.DetectContentType(buffer[:n])
		reader = io.NopCloser(io.MultiReader(bytes.NewReader(buffer[:n]), reader))
	}

	// handle vietnamese language
	encodedFileName := url.PathEscape(doc.FileName)
	disposition := fmt.Sprintf("inline; filename=\"%s\"; filename*=UTF-8''%s", doc.FileName, encodedFileName)

	c.Header("Content-Type", contentType)
	c.Header("Content-Disposition", disposition)
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Cache-Control", "private, max-age=3600")

	io.Copy(c.Writer, reader)
}

// GET /learning-resources/files/:id/downloads
func (h *Handler) Download(c *gin.Context) {

	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(400, gin.H{"error": "invalid id"})
		return
	}

	reader, doc, err := h.service.Read(uint(id))
	if err != nil {
		c.JSON(404, gin.H{"error": "file not found"})
		return
	}
	defer reader.Close()

	// Detect MIME từ nội dung
	buffer := make([]byte, 512)
	n, err := reader.Read(buffer)
	if err != nil && err != io.EOF {
		c.JSON(500, gin.H{"error": "cannot read file"})
		return
	}

	contentType := http.DetectContentType(buffer[:n])

	reader = io.NopCloser(io.MultiReader(
		bytes.NewReader(buffer[:n]),
		reader,
	))

	c.Header("Content-Type", contentType)
	c.Header("Content-Disposition", "attachment; filename=\""+doc.FileName+"\"")

	io.Copy(c.Writer, reader)
}

// DELETE /learning-resources/files/:id
func (h *Handler) Delete(c *gin.Context) {

	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(400, gin.H{"error": "invalid id"})
		return
	}

	if err := h.service.Delete(uint(id)); err != nil {
		c.JSON(500, gin.H{"error": "cannot delete document"})
		return
	}

	c.JSON(200, gin.H{"message": "deleted successfully"})
}

// GET /learning-resources/files
// GET /learning-resources/files?page=1&page_size=10&grade_level=6&subject=math - for query params
func (h *Handler) GetFiles(c *gin.Context) {
	var filter ResourceFilterDTO

	// Bind data from Query String (ex: ?page=1&grade_level=6)
	if err := c.ShouldBindQuery(&filter); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid parameters"})
		return
	}

	result, err := h.service.ListFiles(filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

// GET /api/v1/documents/:id/status
func (h *Handler) GetStatus(c *gin.Context) {
	// Lấy ID từ URL (vd: /api/v1/documents/15/status)
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid document ID"})
		return
	}

	status, err := h.service.GetProcessingStatus(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Document not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"document_id": id,
		"status":      status,
	})
}
