package repository

import (
	"example.com/first-server/database"
)

type Todo struct {
	ID        int    `db:"id"`
	UserEmail string `db:"user_email"`
	Title     string `db:"title"`
	Details   string `db:"details"`
	Done      bool   `db:"done"`
	CreatedAt string `db:"created_at"`
}

func CreateTodo(userEmail, title, details string) (Todo, error) {
	var t Todo
	err := database.DB.Get(&t, `
		INSERT INTO todos (user_email, title, details)
		VALUES ($1,$2,$3)
		RETURNING id, user_email, title, details, done, created_at
	`, userEmail, title, details)
	return t, err
}

func ListTodosFor(userEmail string) ([]Todo, error) {
	var ts []Todo
	err := database.DB.Select(&ts, `
		SELECT id, user_email, title, details, done, created_at
		FROM todos
		WHERE user_email = $1
		ORDER BY created_at DESC
	`, userEmail)
	return ts, err
}

func UpdateTodoByID(id int, title, details string, done bool) error {
	_, err := database.DB.Exec(`
		UPDATE todos SET title=$1, details=$2, done=$3 WHERE id=$4
	`, title, details, done, id)
	return err
}

func DeleteTodoByID(id int) error {
	_, err := database.DB.Exec(`DELETE FROM todos WHERE id=$1`, id)
	return err
}
