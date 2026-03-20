package learningresource

import (
	"github.com/DangBK1412/backend/core-backend/internal/models"
	"github.com/DangBK1412/backend/core-backend/internal/shared/repository"
	"gorm.io/gorm"
)

type ResourceRepository interface {
	CreateDocument(document *models.Document) error
	CreateKnowledgeBase(Knowledge *models.KnowledgeBase) error
	CreateTeacherResource(TeacherResource *models.TeacherResource) error
	GetByID(documentID uint) (*models.Document, error)
	Delete(documentID uint) error
	GetFiles(filter ResourceFilterDTO) ([]models.KnowledgeBase, int64, error)
	WithTransaction(fn func(txRepo ResourceRepository) error) error
	NewWithDB(tx *gorm.DB) ResourceRepository
}

type Repository struct {
	db               *gorm.DB
	Documents        *repository.BaseRepository[models.Document]
	KnowledgeBases   *repository.BaseRepository[models.KnowledgeBase]
	TeacherResources *repository.BaseRepository[models.TeacherResource]
}

func NewRepository(db *gorm.DB) *Repository {
	if db == nil {
		panic("NewRepository: provided gorm.DB is nil. Check your DB initialization in main.go")
	}

	return &Repository{
		db:               db,
		Documents:        repository.NewBaseRepository[models.Document](db),
		KnowledgeBases:   repository.NewBaseRepository[models.KnowledgeBase](db),
		TeacherResources: repository.NewBaseRepository[models.TeacherResource](db),
	}
}

func (r *Repository) CreateDocument(document *models.Document) error {
	return r.Documents.Create(document)
}

func (r *Repository) CreateKnowledgeBase(Knowledge *models.KnowledgeBase) error {
	return r.KnowledgeBases.Create(Knowledge)
}

func (r *Repository) CreateTeacherResource(TeacherResource *models.TeacherResource) error {
	return r.TeacherResources.Create(TeacherResource)
}

func (r *Repository) GetByID(documentID uint) (*models.Document, error) {
	return r.Documents.GetByID(documentID)
}

func (r *Repository) Delete(documentID uint) error {
	return r.Documents.Delete(documentID)
}

func (r *Repository) NewWithDB(tx *gorm.DB) ResourceRepository {
    return &Repository{
        Documents:        r.Documents.NewWithDB(tx),
        KnowledgeBases:   r.KnowledgeBases.NewWithDB(tx),
        TeacherResources: r.TeacherResources.NewWithDB(tx),
        db:               tx,
    }
}

func (r *Repository) WithTransaction(fn func(txRepo ResourceRepository) error) error {
    return r.db.Transaction(func(tx *gorm.DB) error {
        return fn(NewRepository(tx)) // NewRepository returns *Repository which implements the interface
    })
}

func FilterByGrade(grade int) func(db *gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		if grade > 0 {
			return db.Where("grade_level = ?", grade)
		}
		return db
	}
}

func Paginate(page, pageSize int) func(db *gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		offset := (page - 1) * pageSize
		return db.Offset(offset).Limit(pageSize)
	}
}

func FilterBySubject(subject string) func(db *gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		if subject != "" {
			return db.Where("subject_category = ?", subject)
		}
		return db
	}
}

func (r *Repository) GetFiles(filter ResourceFilterDTO) ([]models.KnowledgeBase, int64, error) {
	var data []models.KnowledgeBase
	var total int64
	Document := "Document" // query string

	baseQuery := r.db.Model(&models.KnowledgeBase{}).
		Scopes(
			FilterByGrade(filter.GradeID),
			FilterBySubject(filter.Subject),
		)

	// count valid before paginate
	if err := baseQuery.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := baseQuery.
		Preload(Document).
		Scopes(Paginate(filter.Page, filter.PageSize)).
		Find(&data).Error

	return data, total, err
}
