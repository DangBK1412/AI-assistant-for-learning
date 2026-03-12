package academic

import (
	"fmt"
	"time"

	"github.com/DangBK1412/math-assistant-backend/core-backend/internal/models"
)

type AcademicService interface {
	GetClassroomByID(classroomID uint) (*models.Classes, error)
	CreateClassroom(classroom *models.Classes) error
	CreateSemester(semester *models.Semester) error
	AssignStudentToClass(studentID uint, classID uint) error
}

type Service struct {
	repo AcademicRepository
}

func NewService(repo AcademicRepository) *Service {
	return &Service{repo: repo}
}

func (s *Service) GetClassroomByID(classroomID uint) (*models.Classes, error) {
	return s.repo.GetClassroomByID(classroomID)
}

func (s *Service) CreateClassroom(classroom *models.Classes) error {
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

// when using transaction
// func (s *Service) AssignStudentToClassWithDB(db *gorm.DB, studentID, classID uint) error {
// 	// use db instead of s.repo.db
// 	return db.Create(&StudentClass{StudentID: studentID, ClassID: classID}).Error
// }
