package learningresource

import (
	"errors"

	"github.com/DangBK1412/backend/core-backend/internal/models"
	"github.com/DangBK1412/backend/core-backend/internal/shared/repository"
	"gorm.io/gorm"
)

type ResourceRepository interface {
	CreateDocument(document *models.Document) error
	GetByID(documentID uint) (*models.Document, error)
	Delete(documentID uint) error
	GetFiles(filter ResourceFilterDTO) ([]models.Document, int64, error)
	WithTransaction(fn func(txRepo ResourceRepository) error) error
	NewWithDB(tx *gorm.DB) ResourceRepository

	GetDocumentStatus(id uint) (string, error)
}

type Repository struct {
	db        *gorm.DB
	Documents *repository.BaseRepository[models.Document]
	// KnowledgeBases   *repository.BaseRepository[models.KnowledgeBase]
	// TeacherResources *repository.BaseRepository[models.TeacherResource]
}

func NewRepository(db *gorm.DB) *Repository {
	if db == nil {
		panic("NewRepository: provided gorm.DB is nil. Check your DB initialization in main.go")
	}

	return &Repository{
		db:        db,
		Documents: repository.NewBaseRepository[models.Document](db),
		// KnowledgeBases:   repository.NewBaseRepository[models.KnowledgeBase](db),
		// TeacherResources: repository.NewBaseRepository[models.TeacherResource](db),
	}
}

func (r *Repository) CreateDocument(document *models.Document) error {
	return r.Documents.Create(document)
}

func (r *Repository) GetByID(documentID uint) (*models.Document, error) {
	return r.Documents.GetByID(documentID)
}

func (r *Repository) Delete(documentID uint) error {
	return r.Documents.Delete(documentID)
}

func (r *Repository) NewWithDB(tx *gorm.DB) ResourceRepository {
	return &Repository{
		Documents: r.Documents.NewWithDB(tx),
		db:        tx,
	}
}

func (r *Repository) WithTransaction(fn func(txRepo ResourceRepository) error) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		return fn(NewRepository(tx)) // NewRepository returns *Repository which implements the interface
	})
}

func (r *Repository) GetFiles(filter ResourceFilterDTO) ([]models.Document, int64, error) {
	// 1. Định nghĩa các filters
	filterByGrade := func(db *gorm.DB) *gorm.DB {
		if filter.GradeID > 0 {
			return db.Where("grade_level = ?", filter.GradeID)
		}
		return db
	}

	// 2. Gọi GetWithScopes (truyền page và pageSize riêng biệt)
	return r.Documents.GetWithScopes(
		filter.Page,
		filter.PageSize,
		filterByGrade,
	)
}

func (r *Repository) GetDocumentStatus(id uint) (string, error) {
	if r.db == nil {
		return "", errors.New("database connection is nil")
	}
	var doc models.Document
	// Chỉ lấy cột cần thiết để tối ưu hiệu suất
	err := r.db.Model(&models.Document{}).Select("processing_status").Where("id = ?", id).First(&doc).Error
	return doc.ProcessingStatus, err
}
