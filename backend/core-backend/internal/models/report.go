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
