package models

import (
	"time"

	"gorm.io/datatypes"
)

type Message struct {
	ID             uint            `json:"id" gorm:"primaryKey;autoIncrement"`
	SessionID      uint            `json:"session_id"`
	SenderRole     string         `json:"sender_role"`
	Content        string         `json:"content"`
	ReasoningSteps datatypes.JSON `json:"reasoning_steps" gorm:"type:jsonb"`
	CreatedAt      time.Time      `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt      time.Time      `json:"updated_at" gorm:"autoUpdateTime"`
}
