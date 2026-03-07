package auth

type RegisterRequest struct {
    Username string `json:"username" binding:"required"`
    Password string `json:"password" binding:"required"`
    Fullname string `json:"full_name"`
    Email    string `json:"email" binding:"required,email"`
    Role     string `json:"role" binding:"required,oneof=admin teacher student"`
}

type BulkRegisterRequest struct {
	ClassID uint `json:"class_id" binding:"required"`
	Students []RegisterRequest `json:"students" binding:"required,dive"`
}

type RegisterResult struct {
    Email   string `json:"email"`
    Username string `json:"username"`
    Status  string `json:"status"` // "success" or "failed"
    Message string `json:"message"` // error message if failed
}