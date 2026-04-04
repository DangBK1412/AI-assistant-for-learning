package academic

import (
	"errors"
	"fmt"
	"time"

	"github.com/DangBK1412/backend/core-backend/internal/models"
	"gorm.io/gorm"
)

type AcademicService interface {
	CreateClassroom(classroom *models.Class) error
	CreateSemester(semester *models.Semester) error

	AssignStudentToClass(studentID uint, classID uint) error
	AssignStudentsToClassBulk(enrollments []models.ClassEnrollment) error
	AssignStudentsToClassBulkWithTx(tx *gorm.DB, enrollments []models.ClassEnrollment) error

	GetClassroomByID(classroomID uint) (*models.Class, error)
	GetStudentGradeByStudentID(studentID uint) (uint, error)
	GetTeacherClasses(teacherID uint, page, pageSize int, semesterID uint) ([]ClassResponse, int64, error)
	GetStudentsByClass(classID uint, page, pageSize int) ([]StudentListResponse, int64, error)
	GetCurrentSemester() (*SemesterResponse, error)
	GetClassIDByStudentID(studentID uint) (uint, error)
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
	// 1. Lấy học kỳ đang Active
	activeSemester, err := s.repo.GetActiveSemester()
	if err != nil {
		return fmt.Errorf("lỗi truy vấn học kỳ: %w", err)
	}

	// 2. Kiểm tra sự tồn tại của học kỳ
	if activeSemester == nil {
		return errors.New("không tìm thấy học kỳ nào đang hoạt động")
	}

	// 3. Gán SemesterID tự động cho lớp học (QUAN TRỌNG)
	classroom.SemesterID = activeSemester.ID

	// 4. Kiểm tra thời hạn học kỳ (Dùng UTC để đồng nhất nếu server chạy trên Docker/Cloud)
	if time.Now().After(activeSemester.EndDate) {
		return fmt.Errorf("không thể tạo lớp: năm học %s đã kết thúc vào ngày %s",
			activeSemester.AcademicYear, activeSemester.EndDate.Format("02/01/2006"))
	}

	// 5. Kiểm tra khối lớp (Middle School: 6-9)
	if classroom.GradeLevel < 6 || classroom.GradeLevel > 9 {
		return errors.New("khối lớp phải nằm trong khoảng từ 6 đến 9")
	}

	// 6. Thực hiện tạo lớp
	return s.repo.CreateClassroom(classroom)
}

func (s *Service) CreateSemester(semester *models.Semester) error {
	// default new semester is active
	semester.IsActive = true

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

func (s *Service) GetTeacherClasses(teacherID uint, page, pageSize int, semesterID uint) ([]ClassResponse, int64, error) {
	classes, total, err := s.repo.GetClassesByTeacher(teacherID, page, pageSize, semesterID)
	if err != nil {
		return nil, 0, err
	}

	resp := make([]ClassResponse, len(classes))
	for i, c := range classes {
		resp[i] = ToClassResponse(c)
	}

	return resp, total, nil
}

func (s *Service) GetStudentsByClass(classID uint, page, pageSize int) ([]StudentListResponse, int64, error) {

	students, total, err := s.repo.GetStudentsByClassID(classID, page, pageSize)
	if err != nil {
		return nil, 0, fmt.Errorf("service error fetching students: %w", err)
	}

	resp := make([]StudentListResponse, len(students))
	for i, c := range students {
		resp[i] = ToStudentListResponse(c)
	}

	return resp, total, nil
}

func (s *Service) GetCurrentSemester() (*SemesterResponse, error) {
	semester, err := s.repo.GetActiveSemester()
	if err != nil {
		return nil, err
	}

	// Nếu không tìm thấy học kỳ hoạt động (semester là nil)
	if semester == nil {
		return nil, fmt.Errorf("không tìm thấy học kỳ đang hoạt động")
	}

	// Chuyển đổi Model sang DTO
	resp := ToSemesterResponse(*semester)

	return &resp, nil
}

func (s *Service) GetClassIDByStudentID(studentID uint) (uint, error) {
    classID, err := s.repo.GetClassIDByStudentID(studentID)
    if err != nil {
        return 0, fmt.Errorf("lỗi khi lấy ID lớp học của học sinh: %w", err)
    }
    
    if classID == 0 {
        return 0, errors.New("học sinh chưa được phân vào lớp nào trong học kỳ hiện tại")
    }

    return classID, nil
}
