package response

import "github.com/gin-gonic/gin"

type Envelope struct {
	Success bool   `json:"success"`
	Data    any    `json:"data,omitempty"`
	Error   *Error `json:"error,omitempty"`
	RequestID string `json:"request_id,omitempty"`
}

type Error struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func OK(c *gin.Context, data any) {
	c.JSON(200, Envelope{Success: true, Data: data, RequestID: c.GetString("request_id")})
}

func Created(c *gin.Context, data any) {
	c.JSON(201, Envelope{Success: true, Data: data, RequestID: c.GetString("request_id")})
}

func Error(c *gin.Context, status int, code, msg string) {
	c.JSON(status, Envelope{Success: false, Error: &Error{Code: code, Message: msg}, RequestID: c.GetString("request_id")})
}