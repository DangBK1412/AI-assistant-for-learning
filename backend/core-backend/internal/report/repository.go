package report

import (
	"github.com/DangBK1412/backend/core-backend/internal/models"
	"github.com/DangBK1412/backend/core-backend/internal/shared/repository"
	"gorm.io/gorm"
)

type ReportRepository interface {
	GetMistakeStats(topicID, classID uint) ([]MistakeStat, error)
	GetTopicSummary(topicID, classID uint) (*ReportSummary, error)
	GetDB() *gorm.DB
	SaveMistake(mistake *models.MistakeLog) error
	GetStudentProgressList(classID *uint, topicID *uint) ([]models.StudentProgress, error)
}

type Repository struct {
	db              *gorm.DB
	MistakeLogs     *repository.BaseRepository[models.MistakeLog]
	StudentProgress *repository.BaseRepository[models.StudentProgress]
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{
		db:              db,
		MistakeLogs:     repository.NewBaseRepository[models.MistakeLog](db),
		StudentProgress: repository.NewBaseRepository[models.StudentProgress](db),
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

func (r *Repository) GetStudentProgressList(classID *uint, topicID *uint) ([]models.StudentProgress, error) {
	var progressList []models.StudentProgress

	query := r.db

	// student progress query
	query = r.scopeProgressBase(query)

	// filter by classID (if possible)
	if classID != nil && *classID > 0 {
		query = r.scopeFilterByClass(query, *classID)
	}

	// filter by topic (if possible)
	if topicID != nil && *topicID > 0 {
		query = r.scopeFilterByTopic(query, *topicID)
	}

	err := query.Order("mastery_score DESC").Find(&progressList).Error

	return progressList, err
}

func (r *Repository) scopeProgressBase(db *gorm.DB) *gorm.DB {
	return db.Model(&models.StudentProgress{}).Preload("Student")
}

func (r *Repository) scopeFilterByClass(db *gorm.DB, classID uint) *gorm.DB {
	return db.Joins("JOIN class_enrollments ON class_enrollments.student_id = student_progress.student_id").
		Where("class_enrollments.class_id = ?", classID)
}

func (r *Repository) scopeFilterByTopic(db *gorm.DB, topicID uint) *gorm.DB {
	return db.Where("student_progress.topic_id = ?", topicID)
}
