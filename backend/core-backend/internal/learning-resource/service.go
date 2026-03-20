package learningresource

import (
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

	buffer := make([]byte, 512)
	n, err := dto.File.Read(buffer)
	if err != nil && err != io.EOF {
		return err
	}
	mimeType := http.DetectContentType(buffer[:n])

	if _, err := dto.File.Seek(0, io.SeekStart); err != nil {
		fmt.Println("error detect mimeType")
		return err
	}

	// check Whitelist: pdf, doc, docx
	allowedMime := map[string]bool{
		"application/pdf":    true,
		"application/msword": true, // .doc
		"application/vnd.openxmlformats-officedocument.wordprocessingml.document": true,
		"application/zip":          true,
		"application/octet-stream": true,
	}
	if !allowedMime[mimeType] {
		return errors.New("Accept only PDF, DOC, DOCX")
	}

	//save to disk
	path, err := s.storage.Save(dto.File, dto.FileHeader.Filename)
	if err != nil {
		fmt.Println("error save to storage")
		return err
	}

	return s.repo.WithTransaction(func(txRepo ResourceRepository) error {
		doc := models.Document{
			FileName:   dto.FileHeader.Filename,
			FilePath:   path,
			FileSize:   dto.FileHeader.Size,
			MimeType:   mimeType,
			UploadedBy: dto.UserID,
		}

		if err := txRepo.CreateDocument(&doc); err != nil {
			fmt.Println("error create Document")
			return err
		}

		// save on which table base on role
		if dto.Role == "admin" {
			kb := &models.KnowledgeBase{
				Title:      dto.Title,
				GradeLevel: dto.GradeLevel,
				DocumentID: doc.ID, // Lấy ID vừa tạo ở trên
				AdminID:    dto.UserID,
			}
			return txRepo.CreateKnowledgeBase(kb)
		}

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

		return errors.New("Unknown Role saving.")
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
