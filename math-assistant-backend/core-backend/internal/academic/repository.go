package academic

import (
	"fmt"

	"github.com/DangBK1412/math-assistant-backend/core-backend/internal/models"
	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) CreateClassroom(classroom *models.Classes) error {
	return r.db.Create(classroom).Error
}

func (r *Repository) GetClassroomByID(classroomID uint) (*models.Classes, error) {
	var classroom models.Classes
	err := r.db.First(&classroom, classroomID).Error
	return &classroom, err
}

func (r *Repository) CreateSemester(semester *models.Semester) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if semester.IsActive {
			// deactivate current active semester
			if err := tx.Model(&models.Semester{}).
				Where("is_active = ?", true).
				Update("is_active", false).Error; err != nil {
				return err // roll back
			}
		}

		// create new semester
		if err := tx.Create(semester).Error; err != nil {
			return err
		}

		// commit transaction
		return nil
	})
}

func (r *Repository) AssignStudentToClass(studentID uint, classID uint) error {
	// check if student already assigned to class
	var count int64
	err := r.db.Model(&models.ClassEnrollment{}).
		Where("student_id = ? AND class_id = ?", studentID, classID).
		Count(&count).Error
	if err != nil {
		return err
	}
	if count > 0 {
		return fmt.Errorf("student is already assigned to this class")
	}
	// assign student to class
	studentClass := &models.ClassEnrollment{
		StudentID: studentID,
		ClassID:   classID,
	}
	return r.db.Create(studentClass).Error
}
