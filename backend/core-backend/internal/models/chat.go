package models

import (
	"time"

	"gorm.io/datatypes"
)

type Message struct {
	ID             uint           `json:"id" gorm:"primaryKey;autoIncrement"`
	SessionID      uint           `json:"session_id"`
	SenderRole     string         `json:"sender_role"`
	Content        string         `json:"content"`
	ReasoningSteps datatypes.JSON `json:"reasoning_steps" gorm:"type:jsonb"`
	CreatedAt      time.Time      `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt      time.Time      `json:"updated_at" gorm:"autoUpdateTime"`
}

type ChatSession struct {
	ID            uint   `gorm:"primaryKey" json:"id"`
	StudentID     uint   `gorm:"not null" json:"student_id"`
	ClassID       *uint  `json:"class_id"` // using pointer because it might be null
	Title         string `gorm:"size:255" json:"title"`
	SessionStatus string `gorm:"type:varchar(20);default:'active'" json:"session_status"`

	// Timestamps
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	// Relationships
	// Student: session belong to 1 student
	Student User `gorm:"foreignKey:StudentID" json:"-"`

	// Messages: 1 Session has many Messages
	Messages []Message `gorm:"foreignKey:SessionID;constraint:OnDelete:CASCADE" json:"messages,omitempty"`
}

func (ChatSession) TableName() string {
	return "chat_sessions"
}
