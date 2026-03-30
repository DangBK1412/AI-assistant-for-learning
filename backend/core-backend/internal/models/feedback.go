package models

import "time"

type AIFeedback struct {
	ID               uint      `gorm:"primaryKey" json:"id"`
	UserID           *uint     `json:"user_id"`
	MessageID        uint      `gorm:"not null" json:"message_id"`
	FeedbackCategory string    `gorm:"type:varchar(50);not null" json:"feedback_category"` // error, inaccurate, other, correct_but_complex
	Rating           int       `json:"rating"`
	Comment          string    `json:"comment"`
	ReviewStatus     string    `gorm:"default:pending" json:"review_status"` // pending, reviewed, ignored, applied
	ReviewerNote     string    `json:"reviewer_note"`
	ReviewedBy       *uint     `json:"reviewed_by"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`

	Message *Message `gorm:"foreignKey:MessageID" json:"message,omitempty"`
	User    *User    `gorm:"foreignKey:UserID" json:"user,omitempty"`
}
