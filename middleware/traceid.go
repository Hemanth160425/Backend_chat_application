package middleware

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// TraceID middleware adds a unique ID to every request
func TraceID() gin.HandlerFunc {
	return func(c *gin.Context) {

		// create a unique trace ID
		traceID := uuid.NewString()

		// put it in context so handlers can use it
		c.Set("trace_id", traceID)

		// also add to response header for debugging
		c.Header("X-Trace-Id", traceID)

		// continue to next middleware/handler
		c.Next()
	}
}
