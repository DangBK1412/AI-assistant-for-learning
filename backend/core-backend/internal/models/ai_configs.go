package models

import "time"

type AIConfig struct {
	ID      uint  `gorm:"primaryKey;autoIncrement" json:"id"`
	ClassID *uint `gorm:"uniqueIndex:idx_student_class_config" json:"class_id"`

	DetailLevel     int `gorm:"default:3" json:"detail_level"`     // Độ sâu lời giải
	PromptFrequency int `gorm:"default:3" json:"prompt_frequency"` // Tư duy gợi mở
	DifficultyLevel int `gorm:"default:3" json:"difficulty_level"` // Độ khó bài tập

	// Các trường mở rộng cho AI
	IsActive bool `gorm:"default:true" json:"is_active"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (AIConfig) TableName() string {
	return "ai_configs"
}
