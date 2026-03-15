package report

import (
	"gorm.io/gorm"

	"github.com/DangBK1412/backend/core-backend/internal/models"
	"github.com/DangBK1412/backend/core-backend/internal/shared/repository"
)

type ReportRepository interface {
	GetClassPerformance(classID uint) ([]TopicReportResponse, error)
	GetMistakeStats(topicID, classID uint) ([]MistakeStat, error)
	GetTopicSummary(topicID, classID uint) (*ReportSummary, error)
	GetDB() *gorm.DB
	SaveMistake(mistake *models.MistakeLog) error
}

type Repository struct {
	db *gorm.DB
	*repository.BaseRepository[models.MistakeLog]
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{
		db:             db,
		BaseRepository: repository.NewBaseRepository[models.MistakeLog](db),
	}
}

func (r *Repository) GetDB() *gorm.DB {
	return r.db
}

func (r *Repository) SaveMistake(mistake *models.MistakeLog) error {
	return r.Create(mistake)
}

func (r *Repository) GetClassPerformance(classID uint) ([]TopicReportResponse, error) {
	var reports []TopicReportResponse

	// Query: Đếm số lỗi theo từng chủ đề trong một lớp học
	err := r.db.Model(&models.MistakeLog{}).
		Select("topic_id, count(id) as mistake_count").
		Where("class_id = ?", classID).
		Group("topic_id").
		Order("mistake_count DESC").
		Scan(&reports).Error

	return reports, err
}

// Lấy phân phối các loại lỗi
func (r *Repository) GetMistakeStats(topicID, classID uint) ([]MistakeStat, error) {
	var stats []MistakeStat
	// SQL: SELECT mistake_type as type, count(*) as count FROM mistake_logs ... GROUP BY mistake_type
	err := r.db.Model(&models.MistakeLog{}).
		Select("mistake_type as type, count(*) as count").
		Where("topic_id = ? AND class_id = ?", topicID, classID).
		Group("mistake_type").
		Scan(&stats).Error

	// Tính thêm phần trăm ở mức Service hoặc dùng SQL Window Function
	return stats, err
}

// Lấy thông tin tổng quát cho lớp
func (r *Repository) GetTopicSummary(topicID, classID uint) (*ReportSummary, error) {
	var summary ReportSummary
	var count int64 // Khai báo int64 để phù hợp với GORM .Count()

	// 1. Đếm tổng số học sinh
	err := r.db.Table("class_enrollments").
		Where("class_id = ?", classID).
		Count(&count).Error // Truyền &int64 vào đây
	if err != nil {
		return nil, err
	}
	summary.TotalStudents = uint(count) // Gán lại cho int của DTO

	// 2. Tính trung bình mức độ thông thạo
	// Sử dụng Scan trực tiếp vào biến float64
	err = r.db.Table("student_progress").
		Select("COALESCE(AVG(mastery_score), 0)"). // Tránh lỗi null nếu chưa có dữ liệu
		Where("topic_id = ? AND student_id IN (SELECT student_id FROM class_enrollments WHERE class_id = ?)", topicID, classID).
		Scan(&summary.AverageMastery).Error

	return &summary, err
}
