package chat

import "mime/multipart"

type UploadImageDTO struct {
	File       multipart.File
	FileHeader *multipart.FileHeader
	UserID     uint
}

type MessageInput struct {
    Content   string `json:"content" binding:"required"`
    IsGenMode bool   `json:"is_gen_mode"`
}

type StreamResponse struct {
    Content string `json:"content"`
    Role    string `json:"role"`
	Status  string `json:"status,omitempty"` // "streaming", "done", "error"
	InputTokens  int    `json:"input_tokens,omitempty"`
    OutputTokens int    `json:"output_tokens,omitempty"`
}