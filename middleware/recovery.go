package middleware

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

func Recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if rec := recover(); rec != nil {

				trace := c.GetString("trace_id")
				user := c.GetString("userEmail")

				fmt.Printf("[PANIC] trace=%s user=%s error=%v\n", trace, user, rec)

				c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
					"success": false,
					"error": gin.H{
						"message": "internal server error",
						"code":    "INTERNAL_SERVER_ERROR",
					},
					"trace_id":  trace,
					"timestamp": c.GetInt64("timestamp"),
				})
			}
		}()

		c.Next()
	}
}
