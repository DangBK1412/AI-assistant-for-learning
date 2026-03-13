package auth

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	svc AuthService
}

func NewHandler(svc AuthService) *Handler {
	return &Handler{svc: svc}
}

// POST /auth/register-students
func (h *Handler) BulkRegister(c *gin.Context) {
	var req BulkRegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": "Invalid request: " + err.Error()})
		return
	}

	// Only admin and teacher can create student accounts
	role, _ := c.Get("role") // Get role from context (set by AuthMiddleware)

	userRole, ok := role.(string)
	if !ok {
		c.JSON(500, gin.H{"error": "Error retrieving user role"})
	}

	if err := h.svc.BulkCreateStudents(userRole, req); err != nil {
		c.JSON(500, gin.H{"error": "Error creating students: " + err.Error()})
		return
	}

	c.JSON(200, gin.H{"message": "Succesfully created " + strconv.Itoa(len(req.Students)) + " students"})
}

// POST /auth/register-file-csv
func (h *Handler) BulkRegisterCSV(c *gin.Context) {
	fileHeader, err := c.FormFile("file")
	if err != nil {
		c.JSON(400, gin.H{"error": "File is required"})
		return
	}

	classIDstr := c.PostForm("class_id")
	classID, err := strconv.ParseUint(classIDstr, 10, 32)
	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid class_id"})
		return
	}

	file, err := fileHeader.Open()
	if err != nil {
		c.JSON(500, gin.H{"error": "Error opening file: " + err.Error()})
		return
	}
	defer file.Close()

	// Only admin and teacher can create student accounts
	role, exists := c.Get("role") // Get role from context (set by AuthMiddleware)
	if !exists {
		c.JSON(500, gin.H{"error": "User role not found in context"})
		return
	}

	userRole, ok := role.(string)
	if !ok {
		c.JSON(500, gin.H{"error": "Error retrieving user role"})
		return
	}

	results, err := h.svc.ProcessBulkToCSV(file, uint(classID), userRole)
	if err != nil {
		c.JSON(500, gin.H{"error": "Error processing bulk registration: " + err.Error()})
		return
	}

	fileName := "registration_results.csv"
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s", fileName))
	c.Header("Content-Type", "text/csv")

	c.Data(http.StatusOK, "text/csv", results.Bytes())
}

// POST /auth/register-file-excel
func (h *Handler) BulkRegisterExcel(c *gin.Context) {
	fileHeader, err := c.FormFile("file")
	if err != nil {
		c.JSON(400, gin.H{"error": "File is required"})
		return
	}

	classIDstr := c.PostForm("class_id")
	classID, err := strconv.ParseUint(classIDstr, 10, 32)
	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid class_id"})
		return
	}
	file, err := fileHeader.Open()
	if err != nil {
		c.JSON(500, gin.H{"error": "Error opening file: " + err.Error()})
		return
	}
	defer file.Close()

	role, exists := c.Get("role") // Get role from context (set by AuthMiddleware)
	if !exists {
		c.JSON(500, gin.H{"error": "User role not found in context"})
		return
	}

	userRole, ok := role.(string)
	if !ok {
		c.JSON(500, gin.H{"error": "Error retrieving user role"})
		return
	}

	buf, err := h.svc.ProcessBulkToExcel(file, uint(classID), userRole)
	if err != nil {
		c.JSON(500, gin.H{"error": "Lỗi xử lý file Excel"})
		return
	}

	// Headler for excel
	c.Header("Content-Disposition", "attachment; filename=results.xlsx")
	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")

	c.Data(200, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", buf.Bytes())
}

// POST /auth/login
func (h *Handler) Login(c *gin.Context) {
	var input struct {
		Username string `json:"username" binding:"required"`
		Password string `json:"password" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Missing username or password"})
		return
	}

	token, err := h.svc.Login(input.Username, input.Password)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid username or password"})
		return
	}

	// TODO: if production, change domain to real one
	// arg: (name, value, maxAge, path, domain, secure, httpOnly)
	c.SetCookie("token", token, 3600*24, "/", "localhost", false, true)

	c.JSON(http.StatusOK, gin.H{
		"message": "Login successful",
	})
}

// GET /auth/me
func (h *Handler) Me(c *gin.Context) {
	userID := c.GetUint("userID")

	user, err := h.svc.getUserByID(userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"id":   user.ID,
		"name": user.Username,
		"role": user.Role,
	})
}

// POST /auth/reset-password
func (h *Handler) ResetPassword(c *gin.Context) {
	var req struct {
		NewPassword string `json:"new_password" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "New password is required"})
		return
	}
}

// POST /auth/update-password
func (h *Handler) UpdatePassword(c *gin.Context) {
	var req struct {
		OldPassword string `json:"old_password" binding:"required"`
		NewPassword string `json:"new_password" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Old password and new password are required"})
		return
	}

	userID := c.GetUint("userID")
	err := h.svc.UpdatePassword(userID, req.OldPassword, req.NewPassword)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Password updated successfully"})
}

// POST /auth/logout
func (h *Handler) Logout(c *gin.Context) {
	// Để xóa cookie, ta đặt MaxAge = -1
	// Các tham số khác (path, domain, httpOnly) PHẢI khớp với lúc Login
	c.SetCookie("token", "", -1, "/", "localhost", false, true)

	c.JSON(http.StatusOK, gin.H{
		"message": "Logged out successfully",
	})
}
