package handlers

import "github.com/gin-gonic/gin"

const (
	CodeSuccess            = 0
	CodeInvalidBody       = 100001
	CodeMissingFields     = 100002
	CodeInvalidParam      = 100003
	CodeUnauthorized      = 200001
	CodeUserNotFound      = 200002
	CodeInvalidCredentials = 200003
	CodeUserExists        = 200004
	CodeQuestionNotFound  = 300001
	CodeInvalidRevealTime = 300002
	CodeInternalError     = 400001
	CodeDatabaseError     = 400002
)

type Response struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data"`
}

func OK(c *gin.Context, data any) {
	c.JSON(200, Response{Code: CodeSuccess, Message: "success", Data: data})
}

func Created(c *gin.Context, data any) {
	c.JSON(201, Response{Code: CodeSuccess, Message: "success", Data: data})
}

func Fail(c *gin.Context, httpStatus int, code int, message string) {
	c.JSON(httpStatus, Response{Code: code, Message: message, Data: nil})
}

func Unauthorized(c *gin.Context, message string) {
	Fail(c, 401, CodeUnauthorized, message)
}

func BadRequest(c *gin.Context, code int, message string) {
	Fail(c, 400, code, message)
}

func NotFound(c *gin.Context, code int, message string) {
	Fail(c, 404, code, message)
}

func Conflict(c *gin.Context, code int, message string) {
	Fail(c, 409, code, message)
}

func InternalError(c *gin.Context, code int, message string) {
	Fail(c, 500, code, message)
}
