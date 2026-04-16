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
	GetTopicByID(id uint) (*models.Topic, error)

	SaveMistake(mistake *models.MistakeLog) error
	GetStudentProgressList(classID *uint, topicID *uint) ([]models.StudentProgress, error)
	GetHardestTopics(classID *uint, gradeLevel *uint, limit int) ([]HardestTopicResponse, error)
	GetStudentChartData(studentID uint) ([]models.StudentProgress, error)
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

func (r *Repository) GetTopicByID(id uint) (*models.Topic, error) {
	var topic models.Topic
	if err := r.db.First(&topic, id).Error; err != nil {
		return nil, err
	}
	return &topic, nil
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
	var scopes []func(*gorm.DB) *gorm.DB

	scopes = append(scopes, func(db *gorm.DB) *gorm.DB {
		return db.Preload("Student")
	})

	if classID != nil && *classID > 0 {
		scopes = append(scopes, func(db *gorm.DB) *gorm.DB {
			return db.Joins("JOIN class_enrollments ON class_enrollments.student_id = student_progress.student_id").
				Where("class_enrollments.class_id = ?", *classID)
		})
	}

	if topicID != nil && *topicID > 0 {
		scopes = append(scopes, func(db *gorm.DB) *gorm.DB {
			return db.Where("student_progress.topic_id = ?", *topicID)
		})
	}

	scopes = append(scopes, func(db *gorm.DB) *gorm.DB {
		return db.Preload("Student").Order("mastery_score DESC")
	})

	data, _, err := r.StudentProgress.GetWithScopes(0, 0, scopes...)

	return data, err
}

func (r *Repository) GetHardestTopics(classID *uint, gradeLevel *uint, limit int) ([]HardestTopicResponse, error) {
	var results []HardestTopicResponse
	var scopes []func(*gorm.DB) *gorm.DB

	// 1. Scope: Join với bảng topics để lấy tên và khối lớp
	scopes = append(scopes, func(db *gorm.DB) *gorm.DB {
		return db.Table("mistake_logs").
			Select("mistake_logs.topic_id, topics.topic_name, topics.grade_level, " +
				"COUNT(DISTINCT mistake_logs.student_id) as total_user, " +
				"COUNT(mistake_logs.id) as total_mistake").
			Joins("JOIN topics ON topics.id = mistake_logs.topic_id")
	})

	if classID != nil && *classID > 0 {
		scopes = append(scopes, func(db *gorm.DB) *gorm.DB {
			return db.Where("mistake_logs.class_id = ?", *classID)
		})
	}

	if gradeLevel != nil && *gradeLevel > 0 {
		scopes = append(scopes, func(db *gorm.DB) *gorm.DB {
			return db.Where("topics.grade_level = ?", *gradeLevel)
		})
	}

	scopes = append(scopes, func(db *gorm.DB) *gorm.DB {
		return db.Group("mistake_logs.topic_id, topics.topic_name, topics.grade_level").
			Order("total_mistake DESC")
	})

	query := r.db.Model(&models.MistakeLog{}).Scopes(scopes...)

	// Lưu ý: GetWithScopes thường trả về []T (MistakeLog), nhưng ở đây ta cần Aggregate data
	// nên ta sẽ dùng query trực tiếp hoặc tùy biến một chút từ query đã build qua Scopes
	err := query.Limit(limit).Scan(&results).Error
	if err != nil {
		return nil, err
	}

	for i := range results {
		var topType string
		r.db.Table("mistake_logs").
			Select("mistake_type").
			Where("topic_id = ?", results[i].TopicID).
			Scopes(func(db *gorm.DB) *gorm.DB {
				if classID != nil && *classID > 0 {
					return db.Where("class_id = ?", *classID)
				}
				return db
			}).
			Group("mistake_type").
			Order("COUNT(id) DESC").
			Limit(1).
			Scan(&topType)

		results[i].TopMistake = topType
	}

	return results, nil
}

func (r *Repository) GetStudentChartData(studentID uint) ([]models.StudentProgress, error) {
	var progress []models.StudentProgress

	// Lấy dữ liệu từ 5 tháng trước đến nay
	err := r.db.Where("student_id = ? AND recorded_at >= CURRENT_DATE - INTERVAL '5 months'", studentID).
		Order("recorded_at ASC").
		Find(&progress).Error

	return progress, err
}
