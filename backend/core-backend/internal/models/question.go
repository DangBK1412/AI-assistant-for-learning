package models

import "time"

type Question struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	TopicID    uint      `json:"topic_id"`
	Content    string    `json:"content"`
	Difficulty string    `json:"difficulty"` // easy, medium, hard
	Solution   string    `json:"solution"`
	CreatedAt  time.Time `json:"created_at"`
}
