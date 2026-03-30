package chat

import "mime/multipart"

type UploadImageDTO struct {
	File       multipart.File
	FileHeader *multipart.FileHeader
	UserID     uint
}

type PythonChatRequest struct {
    Model       string          `json:"model"`
    Messages    []PythonMessage `json:"messages"`
    Temperature float64         `json:"temperature"`
    MaxTokens   int             `json:"max_tokens"`
}

type PythonMessage struct {
    Role    string `json:"role"`
    Content string `json:"content"`
}

type PythonAIResponse struct {
	ID      string `json:"id"`
	Choices []struct {
		Message struct {
			Role    string `json:"role"`
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
	Usage struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
		TotalTokens      int `json:"total_tokens"`
	} `json:"usage"`
}

type CreateFeedbackDTO struct {
	MessageID        uint   `json:"message_id" binding:"required"`
	FeedbackCategory string `json:"feedback_category" binding:"required"`
	Rating           int    `json:"rating" binding:"max=5"`
	Comment          string `json:"comment"`
}
