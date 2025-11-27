package middleware

import (
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
)

func Logging() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		// process request
		c.Next()

		// after handler runs
		duration := time.Since(start)
		status := c.Writer.Status()
		method := c.Request.Method
		path := c.Request.URL.Path

		user := c.GetString("userEmail")
		trace := c.GetString("trace_id")

		if user == "" {
			user = "anonymous"
		}

		fmt.Printf("[%s] %s %d (%v) user=%s trace=%s\n",
			method, path, status, duration, user, trace,
		)
	}
}
