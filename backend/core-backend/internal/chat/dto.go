package chat

import "mime/multipart"

type UploadImageDTO struct {
	File       multipart.File
	FileHeader *multipart.FileHeader
	UserID     uint
}