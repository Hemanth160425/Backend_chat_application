package handlers

import (
	"net/http"

	"example.com/first-server/dto"
	"example.com/first-server/services"
	"github.com/gin-gonic/gin"
)

func GetProfile(c *gin.Context) {
	user := c.GetString("userEmail")

	profile, err := services.GetProfile(user)
	if err != nil {
		SendError(c, http.StatusInternalServerError, err.Error(), "PROFILE_FETCH_FAILED")
		return
	}

	SendSuccess(c, http.StatusOK, profile)
}

func UpdateProfile(c *gin.Context) {
	var body dto.UpdateProfileDTO

	if err := c.ShouldBindJSON(&body); err != nil {
		SendError(c, http.StatusBadRequest, "invalid input", "INVALID_DATA")
		return
	}

	user := c.GetString("userEmail")

	updated, err := services.UpdateProfile(user, body.Username)
	if err != nil {
		SendError(c, http.StatusInternalServerError, err.Error(), "PROFILE_UPDATE_FAILED")
		return
	}

	SendSuccess(c, http.StatusOK, updated)
}
