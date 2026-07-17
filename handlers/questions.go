package handlers

import (
	"database/sql"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/mfb27/no-peek/db"
	"github.com/mfb27/no-peek/models"
)

func CreateQuestion(database *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := c.Get("userID")
		if !ok {
			Unauthorized(c, "unauthorized")
			return
		}

		var req struct {
			Title      string `json:"title"`
			Content    string `json:"content"`
			Answer     string `json:"answer"`
			RevealTime string `json:"reveal_time"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			BadRequest(c, CodeInvalidBody, "invalid request body")
			return
		}

		if req.Title == "" || req.Content == "" || req.Answer == "" || req.RevealTime == "" {
			BadRequest(c, CodeMissingFields, "all fields are required")
			return
		}

		revealTime, err := time.ParseInLocation("2006-01-02T15:04", req.RevealTime, time.Local)
		if err != nil {
			BadRequest(c, CodeInvalidRevealTime, "invalid reveal time format")
			return
		}

		if revealTime.Before(time.Now()) {
			BadRequest(c, CodeInvalidRevealTime, "reveal time must be in the future")
			return
		}

		q := &models.Question{
			UserID:     userID.(int64),
			Title:      req.Title,
			Content:    req.Content,
			Answer:     req.Answer,
			RevealTime: revealTime,
			Status:     models.StatusPending,
		}

		id, err := db.CreateQuestion(database, q)
		if err != nil {
			InternalError(c, CodeDatabaseError, "failed to create question")
			return
		}

		Created(c, gin.H{
			"id":          id,
			"title":       req.Title,
			"status":      "pending",
			"reveal_time": revealTime.Format(time.RFC3339),
		})
	}
}

func ViewQuestion(database *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := c.Get("userID")
		if !ok {
			Unauthorized(c, "unauthorized")
			return
		}

		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			BadRequest(c, CodeInvalidParam, "invalid question id")
			return
		}

		q, err := db.GetQuestionByID(database, id, userID.(int64))
		if err != nil {
			NotFound(c, CodeQuestionNotFound, "question not found")
			return
		}

		isOwner := q.UserID == userID.(int64)

		resp := gin.H{
			"id":          q.ID,
			"title":       q.Title,
			"content":     q.Content,
			"status":      string(q.Status),
			"reveal_time": q.RevealTime.Format(time.RFC3339),
			"created_at":  q.CreatedAt.Format(time.RFC3339),
			"is_owner":    isOwner,
		}
		if isOwner {
			resp["share_token"] = q.ShareToken
		}
		if q.IsRevealed() {
			resp["answer"] = q.Answer
			if q.RevealedAt != nil {
				resp["revealed_at"] = q.RevealedAt.Format(time.RFC3339)
			}
		} else if isOwner {
			resp["answer"] = q.Answer
		} else {
			resp["answer"] = nil
		}
		OK(c, resp)
	}
}

func ViewQuestionByShareToken(database *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := c.Param("token")
		if token == "" {
			BadRequest(c, CodeInvalidParam, "missing share token")
			return
		}

		q, err := db.GetQuestionByShareToken(database, token)
		if err != nil {
			NotFound(c, CodeQuestionNotFound, "question not found")
			return
		}

		// Public view: answer is only shown when revealed.
		// Non-owner, non-revealed = answer hidden.
		resp := gin.H{
			"id":          q.ID,
			"title":       q.Title,
			"content":     q.Content,
			"status":      string(q.Status),
			"reveal_time": q.RevealTime.Format(time.RFC3339),
			"created_at":  q.CreatedAt.Format(time.RFC3339),
			"is_owner":    false,
		}

		if q.IsRevealed() {
			resp["answer"] = q.Answer
			if q.RevealedAt != nil {
				resp["revealed_at"] = q.RevealedAt.Format(time.RFC3339)
			}
		} else {
			resp["answer"] = nil
		}

		OK(c, resp)
	}
}

func ListQuestions(database *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := c.Get("userID")
		if !ok {
			Unauthorized(c, "unauthorized")
			return
		}

		questions, err := db.ListQuestionsByUser(database, userID.(int64))
		if err != nil {
			InternalError(c, CodeDatabaseError, "failed to list questions")
			return
		}

		resp := make([]gin.H, 0, len(questions))
		for _, q := range questions {
			item := gin.H{
				"id":          q.ID,
				"title":       q.Title,
				"content":     q.Content,
				"status":      string(q.Status),
				"reveal_time": q.RevealTime.Format(time.RFC3339),
				"created_at":  q.CreatedAt.Format(time.RFC3339),
			}
			if q.IsRevealed() {
				item["answer"] = q.Answer
			} else {
				item["answer"] = nil
			}
			resp = append(resp, item)
		}
		OK(c, resp)
	}
}

func DeleteQuestion(database *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := c.Get("userID")
		if !ok {
			Unauthorized(c, "unauthorized")
			return
		}

		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			BadRequest(c, CodeInvalidParam, "invalid question id")
			return
		}

		if err := db.DeleteQuestion(database, id, userID.(int64)); err != nil {
			NotFound(c, CodeQuestionNotFound, "question not found")
			return
		}

		OK(c, nil)
	}
}

func ListAllQuestions(database *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := c.Get("userID")
		if !ok {
			Unauthorized(c, "unauthorized")
			return
		}

		page, _ := strconv.ParseInt(c.DefaultQuery("page", "1"), 10, 64)
		if page < 1 {
			page = 1
		}
		pageSize, _ := strconv.ParseInt(c.DefaultQuery("pageSize", "20"), 10, 64)
		if pageSize < 1 || pageSize > 50 {
			pageSize = 20
		}
		offset := (page - 1) * pageSize

		questions, total, err := db.ListAllQuestions(database, userID.(int64), offset, pageSize)
		if err != nil {
			InternalError(c, CodeDatabaseError, "failed to list questions")
			return
		}

		resp := make([]gin.H, 0, len(questions))
		for _, q := range questions {
			item := gin.H{
				"id":          q.ID,
				"user_id":     q.UserID,
				"username":    q.Username,
				"title":       q.Title,
				"content":     q.Content,
				"status":      q.Status,
				"reveal_time": q.RevealTime.Format(time.RFC3339),
				"created_at":  q.CreatedAt.Format(time.RFC3339),
				"is_followed": q.IsFollowed,
			}
			if q.Status == "revealed" {
				item["answer"] = q.Answer
				if q.RevealedAt != nil {
					item["revealed_at"] = q.RevealedAt.Format(time.RFC3339)
				}
			} else {
				item["answer"] = nil
			}
			resp = append(resp, item)
		}

		OK(c, gin.H{
			"questions": resp,
			"total":     total,
			"page":      page,
			"pageSize":  pageSize,
		})
	}
}

func ListFollowedQuestions(database *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := c.Get("userID")
		if !ok {
			Unauthorized(c, "unauthorized")
			return
		}

		page, _ := strconv.ParseInt(c.DefaultQuery("page", "1"), 10, 64)
		if page < 1 {
			page = 1
		}
		pageSize, _ := strconv.ParseInt(c.DefaultQuery("pageSize", "20"), 10, 64)
		if pageSize < 1 || pageSize > 50 {
			pageSize = 20
		}
		offset := (page - 1) * pageSize

		questions, total, err := db.ListFollowedQuestions(database, userID.(int64), offset, pageSize)
		if err != nil {
			InternalError(c, CodeDatabaseError, "failed to list followed questions")
			return
		}

		resp := make([]gin.H, 0, len(questions))
		for _, q := range questions {
			item := gin.H{
				"id":          q.ID,
				"user_id":     q.UserID,
				"username":    q.Username,
				"title":       q.Title,
				"content":     q.Content,
				"status":      q.Status,
				"reveal_time": q.RevealTime.Format(time.RFC3339),
				"created_at":  q.CreatedAt.Format(time.RFC3339),
				"is_followed": true,
			}
			if q.Status == "revealed" {
				item["answer"] = q.Answer
				if q.RevealedAt != nil {
					item["revealed_at"] = q.RevealedAt.Format(time.RFC3339)
				}
			} else {
				item["answer"] = nil
			}
			resp = append(resp, item)
		}

		OK(c, gin.H{
			"questions": resp,
			"total":     total,
			"page":      page,
			"pageSize":  pageSize,
		})
	}
}

func FollowQuestion(database *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := c.Get("userID")
		if !ok {
			Unauthorized(c, "unauthorized")
			return
		}

		questionID, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			BadRequest(c, CodeInvalidParam, "invalid question id")
			return
		}

		if err := db.FollowQuestion(database, userID.(int64), questionID); err != nil {
			InternalError(c, CodeDatabaseError, "failed to follow question")
			return
		}

		OK(c, gin.H{"followed": true})
	}
}

func UnfollowQuestion(database *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := c.Get("userID")
		if !ok {
			Unauthorized(c, "unauthorized")
			return
		}

		questionID, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			BadRequest(c, CodeInvalidParam, "invalid question id")
			return
		}

		if err := db.UnfollowQuestion(database, userID.(int64), questionID); err != nil {
			if err == sql.ErrNoRows {
				NotFound(c, CodeQuestionNotFound, "not following this question")
				return
			}
			InternalError(c, CodeDatabaseError, "failed to unfollow question")
			return
		}

		OK(c, gin.H{"followed": false})
	}
}
