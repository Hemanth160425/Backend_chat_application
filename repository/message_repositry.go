package repository

import (
	"example.com/first-server/database"
)

type Message struct {
	ID        int    `db:"id"`
	From      string `db:"from"`
	To        string `db:"to"`
	Text      string `db:"text"`
	CreatedAt string `db:"created_at"`
}

func InsertMessage(from, to, text string) (Message, error) {
	var msg Message
	err := database.DB.Get(&msg, `
		INSERT INTO messages ("from","to",text)
		VALUES ($1,$2,$3)
		RETURNING id, "from", "to", text, created_at
	`, from, to, text)
	return msg, err
}

func ListMessagesFor(email string) ([]Message, error) {
	var msgs []Message
	err := database.DB.Select(&msgs, `
		SELECT id, "from", "to", text, created_at
		FROM messages
		WHERE "from" = $1 OR "to" = $1
		ORDER BY created_at DESC
	`, email)
	return msgs, err
}

func DeleteMessageByID(id int) error {
	_, err := database.DB.Exec(`DELETE FROM messages WHERE id=$1`, id)
	return err
}
