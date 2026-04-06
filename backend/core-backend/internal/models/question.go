package models

import "time"

type Question struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	TopicID    uint      `json:"topic_id"`
	Content    string    `json:"content"`    // LaTeX đề bài
	Difficulty string    `json:"difficulty"` // easy, medium, hard
	Solution   string    `json:"solution"`   // LaTeX lời giải
	CreatedAt  time.Time `json:"created_at"`
}
