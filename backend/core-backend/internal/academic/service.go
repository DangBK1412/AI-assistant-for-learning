package academic

import (
	"errors"
	"fmt"
	"time"

	"github.com/DangBK1412/backend/core-backend/internal/models"
	"gorm.io/gorm"
)

type AcademicService interface {
	GetClassroomByID(classroomID uint) (*models.Class, error)
	CreateClassroom(classroom *models.Class) error
	CreateSemester(semester *models.Semester) error
	AssignStudentToClass(studentID uint, classID uint) error
	AssignStudentsToClassBulk(enrollments []models.ClassEnrollment) error
	AssignStudentsToClassBulkWithTx(tx *gorm.DB, enrollments []models.ClassEnrollment) error
	GetStudentGradeByStudentID(studentID uint) (uint, error)
}

type Service struct {
	repo AcademicRepository
}

func NewService(repo AcademicRepository) *Service {
	return &Service{repo: repo}
}

func (s *Service) GetClassroomByID(classroomID uint) (*models.Class, error) {
	return s.repo.GetClassroomByID(classroomID)
}

func (s *Service) CreateClassroom(classroom *models.Class) error {
	semester, err := s.repo.GetSemesterByID(classroom.SemesterID)

	if err != nil {
		return fmt.Errorf("database error when fetching semester: %w", err)
	}

	if semester == nil {
		return errors.New("semester not found")
	}

	if time.Now().After(semester.EndDate) {
		return errors.New("cannot create classroom in a finished semester")
	}

	if classroom.GradeLevel < 6 || classroom.GradeLevel > 9 {
		return errors.New("grade level must be between 6 and 9")
	}

	return s.repo.CreateClassroom(classroom)
}

func (s *Service) CreateSemester(semester *models.Semester) error {

	if semester.StartDate.IsZero() {
		// default start date is now
		semester.StartDate = time.Now()
	}

	if semester.EndDate.IsZero() {
		// default end date is 5 months later
		semester.EndDate = semester.StartDate.AddDate(0, 5, 0)
	}

	if semester.EndDate.Before(semester.StartDate) {
		return fmt.Errorf("End date must be after start date")
	}

	return s.repo.CreateSemester(semester)
}

func (s *Service) AssignStudentToClass(studentID uint, classID uint) error {
	return s.repo.AssignStudentToClass(studentID, classID)
}

func (s *Service) AssignStudentsToClassBulk(enrollments []models.ClassEnrollment) error {
	return s.repo.AssignStudentsToClassBulk(enrollments)
}

// transaction
func (s *Service) AssignStudentsToClassBulkWithTx(tx *gorm.DB, enrollments []models.ClassEnrollment) error {
	return s.repo.NewWithDB(tx).AssignStudentsToClassBulk(enrollments)
}

func (s *Service) GetStudentGradeByStudentID(studentID uint) (uint, error) {
	return s.repo.GetStudentGradeByID(studentID)
}
