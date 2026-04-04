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
	CreateSemester(semester *models.Semester) error

	GetClassroomByID(classroomID uint) (*models.Class, error)
	GetSemesterByID(semesterID uint) (*models.Semester, error)
	GetStudentGradeByID(studentID uint) (uint, error)
	GetClassesByTeacher(teacherID uint, page, pageSize int, semesterID uint) ([]models.Class, int64, error)
	GetStudentsByClassID(classID uint, page, pageSize int) ([]models.User, int64, error)
	GetActiveSemester() (*models.Semester, error)
	GetClassIDByStudentID(studentID uint) (uint, error)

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
		if err := tx.Model(&models.Semester{}).
			Where("is_active = ?", true).
			Update("is_active", false).Error; err != nil {
			return fmt.Errorf("lỗi khi hủy kích hoạt học kỳ cũ: %w", err)
		}

		// Bước 2: Tạo học kỳ mới (đã được Service set IsActive = true)
		if err := tx.Create(semester).Error; err != nil {
			return fmt.Errorf("lỗi khi tạo học kỳ mới: %w", err)
		}

		return nil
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

func (r *Repository) GetStudentGradeByID(studentID uint) (uint, error) {
	var gradeLevel uint

	// Truy vấn: Join ClassEnrollment với Class và Semester
	// Lấy GradeLevel từ bảng Class nơi mà học sinh đó đang theo học
	// và Học kỳ đó phải đang Active.
	err := r.db.Table("class_enrollments").
		Select("classes.grade_level").
		Joins("JOIN classes ON classes.id = class_enrollments.class_id").
		Joins("JOIN semesters ON semesters.id = classes.semester_id").
		Where("class_enrollments.student_id = ?", studentID).
		Where("semesters.is_active = ?", true).
		Order("class_enrollments.enrolled_at DESC"). // Lấy bản ghi mới nhất nếu có nhiều
		Limit(1).
		Scan(&gradeLevel).Error

	if err != nil {
		return 0, err
	}

	return gradeLevel, nil
}

func FilterByTeacherAndSemester(teacherID uint, semesterID uint) func(db *gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		query := db.Where("teacher_id = ?", teacherID)
		if semesterID > 0 {
			query = query.Where("semester_id = ?", semesterID)
		}
		return query
	}
}

func (r *Repository) GetClassesByTeacher(teacherID uint, page, pageSize int, semesterID uint) ([]models.Class, int64, error) {
	// Sử dụng GetWithScopes từ BaseRepository để tận dụng logic phân trang và đếm tổng bản ghi
	return r.Classes.GetWithScopes(
		page,
		pageSize,
		FilterByTeacherAndSemester(teacherID, semesterID),
	)
}

func FilterByClassID(classID uint) func(db *gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		return db.Model(&models.User{}).
			// Join thông qua bảng trung gian ClassEnrollment
			Joins("JOIN class_enrollments ON class_enrollments.student_id = users.id").
			// Lọc theo ClassID
			Where("class_enrollments.class_id = ?", classID)
	}
}

func (r *Repository) GetStudentsByClassID(classID uint, page, pageSize int) ([]models.User, int64, error) {
	var students []models.User
	var total int64

	userRepo := repository.NewBaseRepository[models.User](r.db)

	students, total, err := userRepo.GetWithScopes(
		page,
		pageSize,
		FilterByClassID(classID),
	)

	return students, total, err
}

func (r *Repository) GetActiveSemester() (*models.Semester, error) {
	var semester models.Semester
	err := r.db.Where("is_active = ?", true).First(&semester).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("no active semester found")
		}
		return nil, err
	}
	return &semester, nil
}

func (r *Repository) GetClassIDByStudentID(studentID uint) (uint, error) {
    var classID uint

    // Truy vấn lấy ClassID từ bảng enrollments gắn với học kỳ đang Active
    err := r.db.Table("class_enrollments").
        Select("class_enrollments.class_id").
        Joins("JOIN classes ON classes.id = class_enrollments.class_id").
        Joins("JOIN semesters ON semesters.id = classes.semester_id").
        Where("class_enrollments.student_id = ?", studentID).
        Where("semesters.is_active = ?", true).
        Order("class_enrollments.enrolled_at DESC").
        Limit(1).
        Scan(&classID).Error

    if err != nil {
        return 0, err
    }

    return classID, nil
}