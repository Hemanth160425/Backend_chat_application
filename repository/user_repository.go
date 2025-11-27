package repository

import (
	"time"

	"example.com/first-server/database"
)

type User struct {
	ID           int    `db:"id"`
	Email        string `db:"email"`
	PasswordHash string `db:"password_hash"`
	CreatedAt    time.Time `db:"created_at"`
}

func UserExists(email string) (bool, error) {
	var exists bool
	err := database.DB.Get(&exists, `
		SELECT EXISTS(SELECT 1 FROM users WHERE email=$1)
	`, email)
	return exists, err
}

func CreateUser(email, hash string) error {
	_, err := database.DB.Exec(`
		INSERT INTO users (email, password_hash) 
		VALUES ($1, $2)
	`, email, hash)
	return err
}
func GetUserByEmail(email string) (User, error) {
	var user User
	err := database.DB.Get(&user, `
		SELECT * FROM users WHERE email=$1
	`, email)
	return user, err
}

