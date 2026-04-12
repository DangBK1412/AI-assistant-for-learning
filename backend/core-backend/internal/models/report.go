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
	ID                  uint      `gorm:"primaryKey" json:"id"`
	StudentID           uint      `gorm:"not null" json:"student_id"`
	TopicID             uint      `gorm:"not null" json:"topic_id"`
	LastInteractionAt   time.Time `json:"last_interaction_at"`
	MasteryScore        float64   `gorm:"default:0.0" json:"mastery_score"`
	TotalProblemsSolved int       `gorm:"default:0" json:"total_problems_solved"`
	CreatedAt           time.Time `gorm:"default:CURRENT_TIMESTAMP" json:"created_at"`
	UpdatedAt           time.Time `gorm:"default:CURRENT_TIMESTAMP" json:"updated_at"`

	// Relationships
	Student User  `gorm:"foreignKey:StudentID" json:"student,omitempty"`
	Topic   Topic `gorm:"foreignKey:TopicID" json:"topic,omitempty"`
}
