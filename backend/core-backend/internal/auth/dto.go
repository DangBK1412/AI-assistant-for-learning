package auth

import (
	"time"

	"github.com/DangBK1412/backend/core-backend/internal/models"
)

type RegisterRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
	Fullname string `json:"full_name"`
	Email    string `json:"email" binding:"required,email"`
	Role     string `json:"role" binding:"required,oneof=admin teacher student"`
}

type BulkRegisterRequest struct {
	ClassID  uint              `json:"class_id" binding:"required"`
	Students []RegisterRequest `json:"students" binding:"required,dive"`
}

type RegisterResult struct {
	Email    string `json:"email"`
	Username string `json:"username"`
	Status   string `json:"status"`  // "success" or "failed"
	Message  string `json:"message"` // error message if failed
}

type UserResponse struct {
	ID       uint   `json:"id"`
	Username string `json:"username"`
	Fullname string `json:"full_name"`
	Email    string `json:"email"`
	Role     string `json:"role"`
}

type UserDetailResponse struct {
	UserResponse
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func ToUserResponse(u models.User) UserResponse {
	return UserResponse{
		ID:       u.ID,
		Username: u.Username,
		Fullname: u.FullName,
		Email:    u.Email,
		Role:     u.Role,
	}
}
