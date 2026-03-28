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

func (s *Service) Upload(dto UploadDocument, creatorRole string) (uint, error) { // Sửa kiểu trả về thành (uint, error)
	if creatorRole != "admin" && creatorRole != "teacher" {
		return 0, errors.New("permission denied")
	}

	// 50 << 20 tương đương với 50 * 1024 * 1024 bytes (50MB)
	if dto.FileHeader.Size > 50<<20 {
		return 0, errors.New("file too large (max 50MB)")
	}

	// --- Read buffer để detect MIME ---
	buffer := make([]byte, 512)
	n, err := dto.File.Read(buffer)
	if err != nil && err != io.EOF {
		return 0, err
	}
	mimeType := http.DetectContentType(buffer[:n])

	// --- Rebuild lại reader ---
	fileReader := io.NopCloser(io.MultiReader(
		bytes.NewReader(buffer[:n]),
		dto.File,
	))

	// --- Whitelist MIME ---
	allowedMime := map[string]bool{
		"application/pdf":    true,
		"application/msword": true,
		"application/vnd.openxmlformats-officedocument.wordprocessingml.document": true,
	}

	if !allowedMime[mimeType] {
		return 0, errors.New("Accept only PDF, DOC, DOCX")
	}

	// --- physical save ---
	path, err := s.storage.Save(fileReader, dto.FileHeader.Filename)
	if err != nil {
		return 0, fmt.Errorf("error save to storage: %v", err)
	}

	var createdDocID uint

	// --- 2. Save DB in Transaction ---
	err = s.repo.WithTransaction(func(txRepo ResourceRepository) error {
		doc := models.Document{
			FileName:         dto.FileHeader.Filename,
			FilePath:         path,
			FileSize:         dto.FileHeader.Size,
			MimeType:         mimeType,
			UploadedBy:       dto.UserID,
			ProcessingStatus: "pending",
		}

		if err := txRepo.CreateDocument(&doc); err != nil {
			return err
		}
		createdDocID = doc.ID // Assign id after transaction

		// Phân loại tài liệu
		switch dto.Role {
		case "admin":
			kb := &models.KnowledgeBase{
				Title:      dto.Title,
				GradeLevel: dto.GradeLevel,
				DocumentID: doc.ID,
				AdminID:    dto.UserID,
			}
			return txRepo.CreateKnowledgeBase(kb)
		case "teacher":
			tr := &models.TeacherResource{
				TeacherID:  dto.UserID,
				ClassID:    *dto.ClassID,
				Title:      dto.Title,
				DocumentID: doc.ID,
				IsActive:   true,
			}
			return txRepo.CreateTeacherResource(tr)
		}
		return errors.New("unknown role")
	})

	if err != nil {
		return 0, err
	}

	// --- Kích hoạt AI Worker (Chỉ chạy khi Transaction thành công) ---
	// Chỉ xử lý nếu là PDF (do worker Python hiện tại đang dùng fitz cho PDF)
	if mimeType == "application/pdf" {
		go func() {
			// "tasks.process_pdf" same in python worker
			_, err := s.celeryClient.Delay("tasks.process_pdf", createdDocID, path)
			if err != nil {
				log.Printf("[Celery] Failed to send task for doc %d: %v", createdDocID, err)
			}
		}()
	}

	return createdDocID, nil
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
