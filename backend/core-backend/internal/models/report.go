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
    ID         uint      `gorm:"primaryKey"`
    ParentID   *uint     `json:"parent_id"` // pointer because nullable (root)
    TopicName  string    `json:"topic_name" gorm:"column:topic_name"`
    GradeLevel int       `json:"grade_level"`
    CreatedAt  time.Time `json:"created_at"`
}
