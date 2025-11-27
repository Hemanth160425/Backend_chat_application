package services

import (
	"example.com/first-server/repository"
)

func CreateTodoFor(userEmail, title, details string) (repository.Todo, error) {
	return repository.CreateTodo(userEmail, title, details)
}

func ListTodos(userEmail string) ([]repository.Todo, error) {
	return repository.ListTodosFor(userEmail)
}

func UpdateTodo(id int, title, details string, done bool) error {
	return repository.UpdateTodoByID(id, title, details, done)
}

func DeleteTodo(id int) error {
	return repository.DeleteTodoByID(id)
}

// Handlers-facing wrappers

func CreateTodo(userEmail, title, details string) (repository.Todo, error) {
	return CreateTodoFor(userEmail, title, details)
}

func GetTodos(userEmail string) ([]repository.Todo, error) {
	return ListTodos(userEmail)
}
