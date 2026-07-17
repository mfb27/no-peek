package handlers

import (
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/mfb27/no-peek/auth"
)

func AuthRequired(cfg *auth.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if !strings.HasPrefix(header, "Bearer ") {
			Unauthorized(c, "unauthorized")
			c.Abort()
			return
		}

		tokenStr := strings.TrimPrefix(header, "Bearer ")
		claims, err := cfg.ValidateToken(tokenStr)
		if err != nil {
			Unauthorized(c, "unauthorized")
			c.Abort()
			return
		}

		c.Set("userID", claims.UserID)
		c.Next()
	}
}
