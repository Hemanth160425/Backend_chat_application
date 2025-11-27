package handlers

import (
	"net/http"
	"strconv"

	"example.com/first-server/dto"
	"example.com/first-server/services"
	"github.com/gin-gonic/gin"
)

func CreateTodo(c *gin.Context) {
	var body dto.CreateTodoDTO

	// Validate input
	if err := c.ShouldBindJSON(&body); err != nil {
		SendError(c, http.StatusBadRequest, "invalid input", "INVALID_DATA")
		return
	}

	user := c.GetString("userEmail")

	todo, err := services.CreateTodo(user, body.Title, body.Details)
	if err != nil {
		SendError(c, http.StatusInternalServerError, err.Error(), "TODO_CREATE_FAILED")
		return
	}

	SendSuccess(c, http.StatusCreated, todo)
}

func GetTodos(c *gin.Context) {
	user := c.GetString("userEmail")

	todos, err := services.GetTodos(user)
	if err != nil {
		SendError(c, http.StatusInternalServerError, err.Error(), "TODO_FETCH_FAILED")
		return
	}

	SendSuccess(c, http.StatusOK, todos)
}

func UpdateTodo(c *gin.Context) {
	var body dto.UpdateTodoDTO

	if err := c.ShouldBindJSON(&body); err != nil {
		SendError(c, http.StatusBadRequest, "invalid input", "INVALID_DATA")
		return
	}

	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		SendError(c, http.StatusBadRequest, "invalid todo id", "INVALID_ID")
		return
	}

	// user := c.GetString("userEmail") // currently unused by service

	if err := services.UpdateTodo(id, body.Title, body.Details, body.Done); err != nil {
		SendError(c, http.StatusInternalServerError, err.Error(), "TODO_UPDATE_FAILED")
		return
	}

	SendSuccess(c, http.StatusOK, gin.H{"updated": true})
}

func DeleteTodo(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		SendError(c, http.StatusBadRequest, "invalid todo id", "INVALID_ID")
		return
	}

	// user := c.GetString("userEmail") // currently unused by service

	if err = services.DeleteTodo(id); err != nil {
		SendError(c, http.StatusInternalServerError, err.Error(), "TODO_DELETE_FAILED")
		return
	}

	SendSuccess(c, http.StatusOK, gin.H{"deleted": true})
}
