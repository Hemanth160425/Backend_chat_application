package services

import (
	"example.com/first-server/repository"
)

func SendMessage(from, to, text string) (repository.Message, error) {
	return repository.InsertMessage(from, to, text)
}

func ListMessages(email string) ([]repository.Message, error) {
	return repository.ListMessagesFor(email)
}

// GetMessages is used by handlers; it forwards to ListMessages
func GetMessages(email string) ([]repository.Message, error) {
	return ListMessages(email)
}

func DeleteMessage(id int, user string) error {
	// Optional: verify ownership before deleting (improve later)
	return repository.DeleteMessageByID(id)
}
