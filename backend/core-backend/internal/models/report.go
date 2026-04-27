package models

import "time"

type MistakeLog struct {
	ID          uint   `gorm:"primaryKey"`
	StudentID   uint   `json:"student_id"`
	ClassID     uint   `json:"class_id"`
	TopicID     uint   `json:"topic_id"`
	MistakeType string `json:"mistake_type"`
	MessageID   uint   `json:"message_id"`
	CreatedAt   time.Time
}

type Topic struct {
	ID         uint      `gorm:"primaryKey;column:id"`
	ParentID   *uint     `json:"parent_id" gorm:"column:parent_id"`
	TopicName  string    `json:"topic_name" gorm:"column:topic_name"`
	GradeLevel uint      `json:"grade_level" gorm:"column:grade_level"`
	CreatedAt  time.Time `json:"created_at" gorm:"column:created_at"`
	UpdatedAt  time.Time `json:"updated_at" gorm:"column:updated_at"`
}

type StudentProgress struct {
	ID           uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	StudentID    uint      `gorm:"not null;uniqueIndex:idx_student_topic_date" json:"student_id"`
	TopicID      uint      `gorm:"not null;uniqueIndex:idx_student_topic_date" json:"topic_id"`
	MasteryScore float64   `gorm:"type:float;default:0.0" json:"mastery_score"`
	RecordedAt   time.Time `gorm:"type:date;default:CURRENT_DATE;uniqueIndex:idx_student_topic_date" json:"recorded_at"`

	// Relationships
	Student *User  `gorm:"foreignKey:StudentID;constraint:OnDelete:CASCADE" json:"student,omitempty"`
	Topic   *Topic `gorm:"foreignKey:TopicID;constraint:OnDelete:CASCADE" json:"topic,omitempty"`
}

func (StudentProgress) TableName() string {
	return "student_progress"
}
