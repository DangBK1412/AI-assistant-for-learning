package learningresource

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"

	"github.com/DangBK1412/backend/core-backend/internal/models"
	"github.com/DangBK1412/backend/core-backend/internal/storage"
)

type ResourceService interface {
	Upload(dto UploadDocument, creatorRole string) error
	Read(documentID uint) (io.ReadCloser, *models.Document, error)
	ListFiles(filter ResourceFilterDTO) (map[string]interface{}, error)
	Delete(documentID uint) error
}

type DocumentConverter interface {
	ConvertToPDF(fileReader io.Reader, filename string) (pdfReader io.Reader, newFilename string, err error)
}

type Service struct {
	storage storage.Storage
	repo    ResourceRepository
}

func NewService(storage storage.Storage, repository ResourceRepository) *Service {
	return &Service{storage: storage, repo: repository}
}

func (s *Service) Upload(dto UploadDocument, creatorRole string) error {
	if creatorRole != "admin" && creatorRole != "teacher" {
		return errors.New("permission denied")
	}

	if dto.FileHeader.Size > 10<<20 {
		return errors.New("file too large (max 10MB)")
	}

	// --- Read buffer để detect MIME ---
	buffer := make([]byte, 512)
	n, err := dto.File.Read(buffer)
	if err != nil && err != io.EOF {
		return err
	}

	mimeType := http.DetectContentType(buffer[:n])

	// --- Rebuild lại reader (KHÔNG dùng Seek) ---
	fileReader := io.NopCloser(io.MultiReader(
		bytes.NewReader(buffer[:n]),
		dto.File,
	))

	// --- Whitelist MIME ---
	allowedMime := map[string]bool{
		"application/pdf": true,

		// .doc
		"application/msword": true,

		// .docx
		"application/vnd.openxmlformats-officedocument.wordprocessingml.document": true,

		"application/zip": true,
	}

	if !allowedMime[mimeType] {
		return errors.New("Accept only PDF, DOC, DOCX")
	}

	// --- Save file ---
	path, err := s.storage.Save(fileReader, dto.FileHeader.Filename)
	if err != nil {
		fmt.Println("error save to storage")
		return err
	}

	// --- Save DB ---
	return s.repo.WithTransaction(func(txRepo ResourceRepository) error {

		doc := models.Document{
			FileName:   dto.FileHeader.Filename,
			FilePath:   path,
			FileSize:   dto.FileHeader.Size,
			MimeType:   mimeType,
			UploadedBy: dto.UserID,
		}

		if err := txRepo.CreateDocument(&doc); err != nil {
			return err
		}

		// --- Admin ---
		if dto.Role == "admin" {
			kb := &models.KnowledgeBase{
				Title:      dto.Title,
				GradeLevel: dto.GradeLevel,
				DocumentID: doc.ID,
				AdminID:    dto.UserID,
			}
			return txRepo.CreateKnowledgeBase(kb)
		}

		// --- Teacher ---
		if dto.Role == "teacher" {
			tr := &models.TeacherResource{
				TeacherID:  dto.UserID,
				ClassID:    dto.ClassID,
				Title:      dto.Title,
				DocumentID: doc.ID,
				IsActive:   true,
			}
			return txRepo.CreateTeacherResource(tr)
		}

		return errors.New("unknown role")
	})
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
