package handlers

import (
	"net/http"

	"example.com/first-server/dto"
	"example.com/first-server/services"
	"github.com/gin-gonic/gin"
)

func SendMessage(c *gin.Context) {
	var body dto.SendMessageDTO

	// 1. Validation
	if err := c.ShouldBindJSON(&body); err != nil {
		SendError(c, http.StatusBadRequest, "invalid input", "INVALID_DATA")
		return
	}

	// 2. Extract sender from JWT
	sender := c.GetString("userEmail")

	// 3. Business logic
	message, err := services.SendMessage(sender, body.Receiver, body.Text)
	if err != nil {
		SendError(c, http.StatusInternalServerError, err.Error(), "MESSAGE_SEND_FAILED")
		return
	}

	// 4. Response
	SendSuccess(c, http.StatusCreated, message)
}

func GetMessages(c *gin.Context) {
	user := c.GetString("userEmail")

	messages, err := services.GetMessages(user)
	if err != nil {
		SendError(c, http.StatusInternalServerError, err.Error(), "MESSAGE_FETCH_FAILED")
		return
	}

	SendSuccess(c, http.StatusOK, messages)
}
