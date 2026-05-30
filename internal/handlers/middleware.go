package handlers

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"ancient-texts-platform/internal/services"
)

type Middleware struct {
	scholarService *services.ScholarService
}

func NewMiddleware() *Middleware {
	return &Middleware{
		scholarService: services.NewScholarService(),
	}
}

func (m *Middleware) AuthRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"success": false,
				"error":   "未提供认证令牌",
			})
			c.Abort()
			return
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"success": false,
				"error":   "认证令牌格式错误",
			})
			c.Abort()
			return
		}

		scholarID, err := m.scholarService.ValidateToken(parts[1])
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"success": false,
				"error":   "无效或已过期的令牌",
			})
			c.Abort()
			return
		}

		c.Set("scholar_id", scholarID)
		c.Next()
	}
}

func (m *Middleware) CORSMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}

func GetScholarID(c *gin.Context) uuid.UUID {
	scholarID, exists := c.Get("scholar_id")
	if !exists {
		return uuid.Nil
	}
	return scholarID.(uuid.UUID)
}
