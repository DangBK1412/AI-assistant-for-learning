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
	val, exists := c.Get("role")
	if !exists {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Key 'role' does not exist in context"})
		return
	}

	role, ok := val.(string)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": fmt.Sprintf("Key 'role' exists but is type %T, not string", val),
		})
		return
	}

	results, err := h.svc.ProcessBulkToCSV(file, uint(classID), role)
	if err != nil {
		// c.JSON(500, gin.H{"error": "Error processing bulk registration: " + err.Error()})
		c.JSON(500, gin.H{"error": "Error processing bulk registration: "})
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

	val, exists := c.Get("role")
	if !exists {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Key 'role' does not exist in context"})
		return
	}

	role, ok := val.(string)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": fmt.Sprintf("Key 'role' exists but is type %T, not string", val),
		})
		return
	}

	buf, err := h.svc.ProcessBulkToExcel(file, uint(classID), role)
	if err != nil {
		c.JSON(500, gin.H{"error": "Lỗi xử lý file Excel"})
		return
	}

	fileName := "results.xlsx"
	c.Header("Content-Description", "File Transfer")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s", fileName))
	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Transfer-Encoding", "binary")
	c.Header("Content-Length", fmt.Sprintf("%d", buf.Len())) // Thêm dòng này
	c.Header("Cache-Control", "no-cache")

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

// POST /reset-password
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

// GET /auth/users?page=1&pageSize=10
func (h *Handler) GetAllUsers(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))

	users, total, err := h.svc.GetAllUsers(page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Không thể lấy danh sách người dùng"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":     users,
		"total":    total,
		"page":     page,
		"pageSize": pageSize,
	})
}

// GET /auth/teachers?page=1&pageSize=10
func (h *Handler) GetAllTeachers(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))

	users, total, err := h.svc.GetAllTeachers(page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Không thể lấy danh sách giáo viên"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  users,
		"total": total,
	})
}

// GET /auth/students?page=1&pageSize=10
func (h *Handler) GetAllStudents(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))

	users, total, err := h.svc.GetAllStudents(page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Không thể lấy danh sách học sinh"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  users,
		"total": total,
	})
}

// PATCH /auth/users/:id/toggle-active
func (h *Handler) ToggleUserActive(c *gin.Context) {
    // 1. Lấy userID từ tham số truyền vào trên URL
    idParam := c.Param("id")
    userID, err := strconv.ParseUint(idParam, 10, 32)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "ID người dùng không hợp lệ"})
        return
    }

    // 2. Kiểm tra quyền hạn (Chỉ Admin mới có quyền toggle trạng thái tài khoản)
    val, _ := c.Get("role")
    role := val.(string)
    if role != "admin" {
        c.JSON(http.StatusForbidden, gin.H{"error": "Bạn không có quyền thực hiện hành động này"})
        return
    }

    // 3. Gọi Service để xử lý logic đảo ngược trạng thái is_active
    err = h.svc.ToggleUserActive(uint(userID))
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Không thể cập nhật trạng thái: " + err.Error()})
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "message": "Cập nhật trạng thái tài khoản thành công",
    })
}