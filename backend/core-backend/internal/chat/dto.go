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