package handler

import "github.com/gin-gonic/gin"

// OK writes the standard success envelope. Meta is always null in Phase 1.
func OK(c *gin.Context, status int, message string, data any) {
	c.JSON(status, gin.H{
		"success": true,
		"message": message,
		"data":    data,
		"meta":    nil,
	})
}

// Fail writes the standard error envelope.
func Fail(c *gin.Context, status int, code, message string) {
	c.JSON(status, gin.H{
		"success": false,
		"message": message,
		"error":   gin.H{"code": code},
	})
}
