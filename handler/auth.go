package handlers

import (
	"net/http"

	"example.com/first-server/dto"
	"example.com/first-server/services"
	"github.com/gin-gonic/gin"
)

func RegisterHandler(c *gin.Context) {
	var body dto.RegisterDTO

	// 1) Validate JSON
	if err := c.ShouldBindJSON(&body); err != nil {
		SendError(c, http.StatusBadRequest, "invalid input", "INVALID_DATA")
		return
	}

	// 2) Call service
	err := services.Register(body.Email, body.Password)
	if err != nil {
		SendError(c, http.StatusBadRequest, err.Error(), "REGISTER_FAILED")
		return
	}

	// 3) Success
	SendSuccess(c, http.StatusCreated, gin.H{"status": "registered"})
}

func LoginHandler(c *gin.Context) {
	var body dto.LoginDTO

	if err := c.ShouldBindJSON(&body); err != nil {
		SendError(c, http.StatusBadRequest, "invalid input", "INVALID_DATA")
		return
	}

	token, err := services.Login(body.Email, body.Password)
	if err != nil {
		SendError(c, http.StatusUnauthorized, "invalid credentials", "LOGIN_FAILED")
		return
	}

	SendSuccess(c, http.StatusOK, gin.H{"token": token})
}

