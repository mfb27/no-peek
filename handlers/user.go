package handlers

import (
	"database/sql"

	"github.com/gin-gonic/gin"

	"github.com/mfb27/no-peek/db"
)

func GetMe(database *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := c.Get("userID")
		if !ok {
			Unauthorized(c, "unauthorized")
			return
		}

		user, err := db.GetUserByID(database, userID.(int64))
		if err != nil {
			NotFound(c, CodeUserNotFound, "user not found")
			return
		}

		OK(c, gin.H{
			"id":         user.ID,
			"username":   user.Username,
			"email":      user.Email,
			"created_at": user.CreatedAt.Format("2006-01-02T15:04:05Z"),
		})
	}
}
