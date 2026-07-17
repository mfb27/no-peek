package handlers

import (
	"database/sql"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"

	"github.com/mfb27/no-peek/auth"
	"github.com/mfb27/no-peek/db"
	"github.com/mfb27/no-peek/models"
)

func Register(database *sql.DB, cfg *auth.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req struct {
			Username string `json:"username"`
			Email    string `json:"email"`
			Password string `json:"password"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			BadRequest(c, CodeInvalidBody, "invalid request body")
			return
		}

		if err := models.ValidateUsername(req.Username); err != nil {
			BadRequest(c, CodeInvalidBody, err.Error())
			return
		}
		if err := models.ValidateEmail(req.Email); err != nil {
			BadRequest(c, CodeInvalidBody, err.Error())
			return
		}
		if err := models.ValidatePassword(req.Password); err != nil {
			BadRequest(c, CodeInvalidBody, err.Error())
			return
		}

		hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		if err != nil {
			InternalError(c, CodeInternalError, "internal error")
			return
		}

		userID, err := db.CreateUser(database, req.Username, req.Email, string(hash))
		if err != nil {
			Conflict(c, CodeUserExists, "username or email already exists")
			return
		}

		token, err := cfg.GenerateToken(userID, req.Username)
		if err != nil {
			InternalError(c, CodeInternalError, "internal error")
			return
		}

		Created(c, gin.H{
			"token": token,
			"user": gin.H{
				"id":       userID,
				"username": req.Username,
			},
		})
	}
}

func Login(database *sql.DB, cfg *auth.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req struct {
			Username string `json:"username"`
			Password string `json:"password"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			BadRequest(c, CodeInvalidBody, "invalid request body")
			return
		}

		user, err := db.GetUserByUsername(database, req.Username)
		if err != nil {
			Unauthorized(c, "invalid credentials")
			return
		}

		if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
			Unauthorized(c, "invalid credentials")
			return
		}

		token, err := cfg.GenerateToken(user.ID, user.Username)
		if err != nil {
			InternalError(c, CodeInternalError, "internal error")
			return
		}

		OK(c, gin.H{
			"token": token,
			"user": gin.H{
				"id":       user.ID,
				"username": user.Username,
			},
		})
	}
}

func Logout() gin.HandlerFunc {
	return func(c *gin.Context) {
		OK(c, gin.H{"message": "logged out"})
	}
}
