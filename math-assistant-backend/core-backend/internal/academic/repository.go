package academic

import (
	"fmt"

	"github.com/DangBK1412/math-assistant-backend/core-backend/internal/models"
	"github.com/DangBK1412/math-assistant-backend/core-backend/internal/shared/repository"

	"gorm.io/gorm"
)

type AcademicRepository interface {
	CreateClassroom(classroom *models.Classes) error
	GetClassroomByID(classroomID uint) (*models.Classes, error)
	CreateSemester(semester *models.Semester) error
	AssignStudentToClass(studentID uint, classID uint) error
}

type Repository struct {
	db         *gorm.DB
	Classes    *repository.BaseRepository[models.Classes]
	Enrollment *repository.BaseRepository[models.ClassEnrollment]
	Semesters  *repository.BaseRepository[models.Semester]
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{
		db:         db,
		Classes:    repository.NewBaseRepository[models.Classes](db),
		Enrollment: repository.NewBaseRepository[models.ClassEnrollment](db),
		Semesters:  repository.NewBaseRepository[models.Semester](db),
	}
}

func (r *Repository) CreateClassroom(classroom *models.Classes) error {
	return r.Classes.Create(classroom)
}

func (r *Repository) GetClassroomByID(classroomID uint) (*models.Classes, error) {
	return r.Classes.GetByID(classroomID)
}

func (r *Repository) CreateSemester(semester *models.Semester) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if semester.IsActive {
			// Deactivate các semester khác
			if err := tx.Model(&models.Semester{}).
				Where("is_active = ?", true).
				Update("is_active", false).Error; err != nil {
				return err
			}
		}
		return tx.Create(semester).Error
	})
}

func (r *Repository) AssignStudentToClass(studentID uint, classID uint) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		var count int64
		// Kiểm tra tồn tại sử dụng tx của transaction
		err := tx.Model(&models.ClassEnrollment{}).
			Where("student_id = ? AND class_id = ?", studentID, classID).
			Count(&count).Error

		if err != nil {
			return err
		}
		if count > 0 {
			return fmt.Errorf("student is already assigned to this class")
		}

		studentClass := &models.ClassEnrollment{
			StudentID: studentID,
			ClassID:   classID,
		}
		return tx.Create(studentClass).Error
	})
}
