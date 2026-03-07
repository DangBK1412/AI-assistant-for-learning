package learningresource

import (
	"github.com/DangBK1412/math-assistant-backend/core-backend/internal/models"
	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) CreateDocument(document *models.Document) error {
	return r.db.Create(document).Error
}

func (r *Repository) CreateKnowledgeBase(Knowledge *models.KnowledgeBase) error {
	return r.db.Create(Knowledge).Error
}

func (r *Repository) CreateTeacherResource(TeacherResource *models.TeacherResource) error {
	return r.db.Create(TeacherResource).Error
}

func (r *Repository) GetByID(documentID uint) (*models.Document, error) {
	var document models.Document
	err := r.db.First(&document, documentID).Error
	return &document, err
}

func (r *Repository) Delete(documentID uint) error {
	return r.db.Delete(&models.Document{}, documentID).Error
}

func (r *Repository) WithTransaction(fn func(txRepo *Repository) error) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		// create new repository with transaction
		txRepo := &Repository{db: tx}
		return fn(txRepo)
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
        Preload("Document").
        Scopes(Paginate(filter.Page, filter.PageSize)).
        Find(&data).Error

    return data, total, err
}
