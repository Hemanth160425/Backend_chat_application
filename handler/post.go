package handlers

import (
	"net/http"
	"strconv"

	"example.com/first-server/dto"
	"example.com/first-server/services"
	"example.com/first-server/utils"
	"github.com/gin-gonic/gin"
)

// Create new post
func CreatePost(c *gin.Context) {
	var body dto.CreatePostDTO

	if err := c.ShouldBindJSON(&body); err != nil {
		SendError(c, 400, "invalid input", "INVALID_DATA")
		return
	}

	body.Content = utils.CleanString(body.Content)

	user := c.GetString("userEmail")

	post, err := services.CreatePost(user, body.Content)
	if err != nil {
		SendError(c, 500, err.Error(), "POST_CREATE_FAILED")
		return
	}

	SendSuccess(c, 201, post)
}

// Get all posts from logged-in user
func GetPosts(c *gin.Context) {
	user := c.GetString("userEmail")

	posts, err := services.GetPosts(user)
	if err != nil {
		SendError(c, http.StatusInternalServerError, err.Error(), "POST_FETCH_FAILED")
		return
	}

	SendSuccess(c, http.StatusOK, posts)
}

// Update a post
func UpdatePost(c *gin.Context) {
	var body dto.UpdatePostDTO

	if err := c.ShouldBindJSON(&body); err != nil {
		SendError(c, http.StatusBadRequest, "invalid input", "INVALID_DATA")
		return
	}

	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		SendError(c, http.StatusBadRequest, "invalid post id", "INVALID_ID")
		return
	}

	// user := c.GetString("userEmail") // currently unused by service

	if err := services.UpdatePost(id, body.Content); err != nil {
		SendError(c, http.StatusInternalServerError, err.Error(), "POST_UPDATE_FAILED")
		return
	}

	SendSuccess(c, http.StatusOK, gin.H{"updated": true})
}

// Delete a post
func DeletePost(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		SendError(c, http.StatusBadRequest, "invalid post id", "INVALID_ID")
		return
	}

	user := c.GetString("userEmail")

	if err := services.DeletePost(user, id); err != nil {
		SendError(c, http.StatusInternalServerError, err.Error(), "POST_DELETE_FAILED")
		return
	}

	SendSuccess(c, http.StatusOK, gin.H{"deleted": true})
}
