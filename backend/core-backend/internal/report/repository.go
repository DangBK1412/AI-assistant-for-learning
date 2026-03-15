package report

import (
	"github.com/DangBK1412/backend/core-backend/internal/models"
	"github.com/DangBK1412/backend/core-backend/internal/shared/repository"
	"gorm.io/gorm"
)

type ReportRepository interface {
	// GetClassPerformance(classID uint) ([]TopicReportResponse, error)
	GetMistakeStats(topicID, classID uint) ([]MistakeStat, error)
	GetTopicSummary(topicID, classID uint) (*ReportSummary, error) // Trả về 2 tham số như Service cũ đang đợi
	GetDB() *gorm.DB
	SaveMistake(mistake *models.MistakeLog) error
}

type Repository struct {
	db          *gorm.DB
	MistakeLogs *repository.BaseRepository[models.MistakeLog]
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{
		db:          db,
		MistakeLogs: repository.NewBaseRepository[models.MistakeLog](db),
	}
}

func (r *Repository) GetDB() *gorm.DB {
	return r.db
}

func (r *Repository) SaveMistake(mistake *models.MistakeLog) error {
	return r.MistakeLogs.Create(mistake)
}

func (r *Repository) GetTopicSummary(topicID, classID uint) (*ReportSummary, error) {
	var summary ReportSummary
	var count int64

	// count student in a class
	err := r.db.Table("class_enrollments").
		Where("class_id = ?", classID).
		Count(&count).Error
	if err != nil {
		return nil, err
	}
	summary.TotalStudents = uint(count)

	// calculate avg mastery from student progress
	err = r.db.Table("student_progress").
		Select("COALESCE(AVG(mastery_score), 0)").
		Where("topic_id = ? AND student_id IN (SELECT student_id FROM class_enrollments WHERE class_id = ?)", topicID, classID).
		Scan(&summary.AverageMastery).Error

	return &summary, err
}

func (r *Repository) GetMistakeStats(topicID, classID uint) ([]MistakeStat, error) {
	var stats []MistakeStat
	err := r.db.Model(&models.MistakeLog{}).
		Select("mistake_type as type, count(*) as count").
		Where("topic_id = ? AND class_id = ?", topicID, classID).
		Group("mistake_type").
		Scan(&stats).Error
	return stats, err
}
