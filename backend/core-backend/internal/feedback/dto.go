package feedback

type CreateFeedbackDTO struct {
	MessageID        uint   `json:"message_id" binding:"required"`
	FeedbackCategory string `json:"feedback_category" binding:"required"`
	Rating           int    `json:"rating" binding:"min=1,max=5"`
	Comment          string `json:"comment"`
}

type ReviewFeedbackDTO struct {
	Status string `json:"review_status" binding:"required"` // reviewed, ignored, applied
	Note   string `json:"reviewer_note"`
}