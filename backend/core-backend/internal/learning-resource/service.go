package learningresource

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"log"
	"math"
	"net/http"
	"os"

	"github.com/DangBK1412/backend/core-backend/internal/models"
	"github.com/DangBK1412/backend/core-backend/internal/storage"
	"github.com/gocelery/gocelery"
)

type ResourceService interface {
	Upload(dto UploadDocument, creatorRole string) (uint, error)
	Read(documentID uint) (io.ReadCloser, *models.Document, error)
	ListFiles(filter ResourceFilterDTO) (map[string]interface{}, error)
	Delete(documentID uint) error
	GetProcessingStatus(id uint) (string, error)
}

type DocumentConverter interface {
	ConvertToPDF(fileReader io.Reader, filename string) (pdfReader io.Reader, newFilename string, err error)
}

type Service struct {
	storage      storage.Storage
	repo         ResourceRepository
	celeryClient *gocelery.CeleryClient
}

func NewService(storage storage.Storage, repository ResourceRepository, celery *gocelery.CeleryClient) *Service {
	return &Service{storage: storage, repo: repository, celeryClient: celery}
}

func (s *Service) Upload(dto UploadDocument, creatorRole string) (uint, error) {
	// 1. Kiểm tra quyền cơ bản
	if creatorRole != "admin" && creatorRole != "teacher" {
		return 0, errors.New("permission denied")
	}

	// 2. Kiểm tra các Dependency (Phòng tránh Nil Pointer)
	if s.storage == nil {
		return 0, errors.New("internal error: storage service not initialized")
	}
	if s.repo == nil {
		return 0, errors.New("internal error: repository not initialized")
	}

	// 3. Kiểm tra dung lượng (Tối đa 50MB)
	if dto.FileHeader.Size > 50<<20 {
		return 0, errors.New("file too large (max 50MB)")
	}

	// 4. Đọc 512 bytes đầu để nhận diện loại file (MIME)
	buffer := make([]byte, 512)
	n, err := dto.File.Read(buffer)
	if err != nil && err != io.EOF {
		return 0, fmt.Errorf("failed to read file: %v", err)
	}
	mimeType := http.DetectContentType(buffer[:n])

	allowedMime := map[string]bool{
		"application/pdf":    true,
		"application/msword": true,
		"application/vnd.openxmlformats-officedocument.wordprocessingml.document": true,
	}

	if !allowedMime[mimeType] {
		return 0, errors.New("invalid file type. Only PDF, DOC, DOCX are accepted")
	}

	// Rebuild lại reader để lưu file vật lý (vì đã đọc mất 512 bytes đầu)
	fileReader := io.NopCloser(io.MultiReader(
		bytes.NewReader(buffer[:n]),
		dto.File,
	))

	path, err := s.storage.Save(fileReader, dto.FileHeader.Filename)
	if err != nil {
		return 0, fmt.Errorf("failed to save file to storage: %v", err)
	}

	doc := models.Document{
		FileName:         dto.FileHeader.Filename,
		FilePath:         path,
		FileSize:         dto.FileHeader.Size,
		Title:            dto.Title,
		MimeType:         mimeType,
		UploadedBy:       dto.UserID,
		GradeLevel:       dto.GradeLevel,
		ClassID:          dto.ClassID,
		ProcessingStatus: "pending",
	}

	if err := s.repo.CreateDocument(&doc); err != nil {
		_ = os.Remove(path) // cleanup file if DB record creation fails
		return 0, fmt.Errorf("failed to create document record: %v", err)
	}

	if mimeType == "application/pdf" && s.celeryClient != nil {
		go func(docID uint, filePath string) {
			// Gọi task Python: tasks.process_pdf
			_, err := s.celeryClient.Delay("tasks.process_pdf", docID, filePath)
			if err != nil {
				log.Printf("[Celery-Error] Failed to send task for doc %d: %v", docID, err)
			}
		}(doc.ID, path)
	}

	return doc.ID, nil
}

func (s *Service) Read(documentID uint) (io.ReadCloser, *models.Document, error) {

	doc, err := s.repo.GetByID(documentID)
	if err != nil {
		return nil, nil, err
	}

	reader, err := s.storage.Get(doc.FilePath)
	if err != nil {
		return nil, nil, err
	}

	return reader, doc, nil
}

func (s *Service) Delete(documentID uint) error {

	doc, err := s.repo.GetByID(documentID)
	if err != nil {
		return err
	}

	return s.repo.WithTransaction(func(txRepo ResourceRepository) error {
		// delete file in storage
		if err := s.storage.Delete(doc.FilePath); err != nil {
			// if file not exist, ignore error and continue to delete record in DB
			if !errors.Is(err, os.ErrNotExist) {
				return err
			}
		}

		// delete record in DB
		if err := txRepo.Delete(documentID); err != nil {
			return err
		}

		return nil
	})
}

func (s *Service) ListFiles(filter ResourceFilterDTO) (map[string]interface{}, error) {
	// valid paging
	if filter.Page <= 0 {
		filter.Page = 1
	}
	if filter.PageSize <= 0 {
		filter.PageSize = 10
	}

	files, total, err := s.repo.GetFiles(filter)
	if err != nil {
		return nil, err
	}

	// 3. calculate metadata for paging in frontend
	totalPages := int(math.Ceil(float64(total) / float64(filter.PageSize)))

	// return map for json
	// TODO: Change to use dto for type-safe
	return map[string]interface{}{
		"items":        files,
		"total":        total,
		"current_page": filter.Page,
		"page_size":    filter.PageSize,
		"total_pages":  totalPages,
	}, nil
}

func (s *Service) GetProcessingStatus(id uint) (string, error) {
	return s.repo.GetDocumentStatus(id)
}
