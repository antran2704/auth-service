package pkg

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

func OK(c *gin.Context, data any) {
	c.JSON(http.StatusOK, gin.H{"data": data})
}

func Error(c *gin.Context, err error) {
	var appErr *AppError
	if errors.As(err, &appErr) {
		c.JSON(appErr.Status, gin.H{"error": appErr})
		return
	}
	c.JSON(http.StatusInternalServerError,
		gin.H{"error": gin.H{"code": "INTERNAL", "message": "internal server error"}})
}

func Unauthorized(c *gin.Context) {
	c.JSON(http.StatusUnauthorized, ErrUnauthorized)
}
