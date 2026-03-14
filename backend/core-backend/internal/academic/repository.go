package academic

import (
	"fmt"

	"github.com/DangBK1412/backend/core-backend/internal/models"
	"github.com/DangBK1412/backend/core-backend/internal/shared/repository"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type AcademicRepository interface {
	CreateClassroom(classroom *models.Class) error
	GetClassroomByID(classroomID uint) (*models.Class, error)
	CreateSemester(semester *models.Semester) error
	GetSemesterByID(semesterID uint) (*models.Semester, error)
	AssignStudentToClass(studentID uint, classID uint) error
	AssignStudentsToClassBulk(enrollments []models.ClassEnrollment) error

	// WithTransaction(fn func(tx *gorm.DB) error) error
    NewWithDB(tx *gorm.DB) *Repository 
}

type Repository struct {
	db         *gorm.DB
	Classes    *repository.BaseRepository[models.Class]
	Enrollment *repository.BaseRepository[models.ClassEnrollment]
	Semesters  *repository.BaseRepository[models.Semester]
}

func NewRepository(tx *gorm.DB) *Repository {
	return &Repository{
		db:         tx,
		Classes:    repository.NewBaseRepository[models.Class](tx),
		Enrollment: repository.NewBaseRepository[models.ClassEnrollment](tx),
		Semesters:  repository.NewBaseRepository[models.Semester](tx),
	}
}

func (r *Repository) NewWithDB(tx *gorm.DB) *Repository {
    return &Repository{
        db:         tx,
        Classes:    r.Classes.NewWithDB(tx),
        Enrollment: r.Enrollment.NewWithDB(tx),
        Semesters:  r.Semesters.NewWithDB(tx),
    }
}

func (r *Repository) CreateClassroom(classroom *models.Class) error {
	return r.Classes.Create(classroom)
}

func (r *Repository) GetClassroomByID(classroomID uint) (*models.Class, error) {
	return r.Classes.GetByID(classroomID)
}

func (r *Repository) GetSemesterByID(semesterID uint) (*models.Semester, error) {
	return r.Semesters.GetByID(semesterID)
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

func (r *Repository) AssignStudentsToClassBulk(enrollments []models.ClassEnrollment) error {
	return r.db.Clauses(clause.OnConflict{DoNothing: true}).Create(&enrollments).Error
}
