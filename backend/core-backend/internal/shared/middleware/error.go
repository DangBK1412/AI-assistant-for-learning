package middleware

import (
	"net/http"
	"github.com/gin-gonic/gin"
)

func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next() // Cho phép các hàm Handler chạy trước

		// Sau khi Handler chạy xong, kiểm tra xem có lỗi phát sinh không
		if len(c.Errors) > 0 {
			err := c.Errors.Last() // Lấy lỗi mới nhất

			// Mặc định là lỗi 500 nếu chưa set status code khác
			statusCode := c.Writer.Status()
			if statusCode == http.StatusOK {
				statusCode = http.StatusInternalServerError
			}

			// Trả về JSON đồng nhất
			c.JSON(statusCode, gin.H{
				"error":   err.Error(),
				"message": err.Meta, // Các thông tin bổ sung nếu có
			})
		}
	}
}