package handlers

import (
	"net/http"

	"example.com/first-server/database"
	"github.com/gin-gonic/gin"
)

func HealthHandler(c *gin.Context) {
	SendSuccess(c, http.StatusOK, gin.H{"status": "ok"})
}

func ReadyHandler(c *gin.Context) {
	if err := database.DB.Ping(); err != nil {
		SendError(c, http.StatusServiceUnavailable,
			"database not ready",
			"DB_NOT_READY",
		)
		return
	}

	SendSuccess(c, http.StatusOK, gin.H{"ready": true})
}
