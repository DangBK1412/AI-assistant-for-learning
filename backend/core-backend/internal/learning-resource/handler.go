package learningresource

import (
	"fmt"
	"io"
	"mime"
	"net/http"
	"path/filepath"
	"strconv"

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

	userID := c.GetUint("userID")
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	val, exists := c.Get("role")
	if !exists {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Key 'role' does not exist in context"})
		return
	}

	role, ok := val.(string)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": fmt.Sprintf("Key 'role' exists but is type %T, not string", val),
		})
		return
	}

	file, header, err := c.Request.FormFile("file")

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid file"})
		return
	}

	defer file.Close()

	// get info from middle and Form
	// default is 0 mean no class
	classID, _ := strconv.ParseUint(c.DefaultPostForm("class_id", "0"), 10, 32)
	//default is 0 mean no grade
	grade, err := strconv.Atoi(c.DefaultPostForm("grade_level", "0"))
	title := c.PostForm("title")
	if title == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No title!"})
		return
	}

	dto := UploadDocument{
		File:       file,
		FileHeader: header,
		UserID:     userID,
		Role:       role,
		Title:      c.PostForm("title"),
		GradeLevel: grade,
		ClassID:    uint(classID),
	}

	err = h.service.Upload(dto, role)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "uploaded"})
}

// GET /learning-resources/files/:id/views
func (h *Handler) View(c *gin.Context) {

	idParam := c.Param("id")
	id, _ := strconv.Atoi(idParam)

	reader, doc, err := h.service.Read(uint(id))
	if err != nil {
		c.JSON(404, gin.H{"error": "file not found"})
		return
	}
	defer reader.Close()

	// detect content type theo file extension
	contentType := mime.TypeByExtension(filepath.Ext(doc.FileName))
	if contentType == "" {
		contentType = "application/octet-stream"
	}

	c.Header("Content-Type", contentType)
	c.Header("Content-Disposition", "inline; filename="+doc.FileName)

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

	contentType := mime.TypeByExtension(filepath.Ext(doc.FileName))
	if contentType == "" {
		contentType = "application/octet-stream"
	}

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
