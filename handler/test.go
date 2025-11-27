package handlers

import "github.com/gin-gonic/gin"

func CrashTest(c *gin.Context) {
	panic("something went wrong in code!")
}
