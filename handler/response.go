package handlers

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// standard advanced response shape (style 3)
type APIResponse struct {
	Success   bool        `json:"success"`
	Data      interface{} `json:"data,omitempty"`
	Error     interface{} `json:"error,omitempty"`
	TraceID   string      `json:"trace_id"`
	Timestamp int64       `json:"timestamp"`
}

func newTraceID() string {
	return uuid.NewString()
}

func nowUnix() int64 {
	return time.Now().Unix()
}

func SendSuccess(c *gin.Context, status int, data interface{}) {
	resp := APIResponse{
		Success:   true,
		Data:      data,
		TraceID:   newTraceID(),
		Timestamp: nowUnix(),
	}
	c.JSON(status, resp)
}

func SendError(c *gin.Context, status int, message string, code string) {
	errObj := map[string]string{"message": message, "code": code}
	resp := APIResponse{
		Success:   false,
		Error:     errObj,
		TraceID:   newTraceID(),
		Timestamp: nowUnix(),
	}
	c.JSON(status, resp)
}
