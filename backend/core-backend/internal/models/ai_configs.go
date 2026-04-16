package models

import "time"

type AIConfig struct {
	ID               uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	// Mỗi học sinh có một cấu hình riêng cho từng lớp học
	StudentID        uint      `gorm:"not null;uniqueIndex:idx_student_class_config" json:"student_id"`
	ClassID          *uint     `gorm:"uniqueIndex:idx_student_class_config" json:"class_id"`
	
	DetailLevel      int       `gorm:"default:3" json:"detail_level"`      // Độ sâu lời giải
	PromptFrequency  int       `gorm:"default:3" json:"prompt_frequency"`  // Tư duy gợi mở
	DifficultyLevel  int       `gorm:"default:3" json:"difficulty_level"`  // Độ khó bài tập
	
	// Các trường mở rộng cho AI
	TeachingStyle    string    `gorm:"type:varchar(50);default:'encouraging'" json:"teaching_style"` 
	IsActive         bool      `gorm:"default:true" json:"is_active"`
	
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`

	// Relationships
	Student          *User     `gorm:"foreignKey:StudentID;constraint:OnDelete:CASCADE" json:"student,omitempty"`
	Class            *Class    `gorm:"foreignKey:ClassID;constraint:OnDelete:SET NULL" json:"class,omitempty"`
}

// TableName chỉ định tên bảng rõ ràng cho GORM
func (AIConfig) TableName() string {
	return "ai_configs"
}