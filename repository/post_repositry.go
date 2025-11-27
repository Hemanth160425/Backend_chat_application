package repository

import (
	database "example.com/first-server/database"
)

type Post struct {
	ID        int    `db:"id"`
	UserEmail string `db:"user_email"`
	Content   string `db:"content"`
	CreatedAt string `db:"created_at"`
}

func CreatePost(userEmail, content string) (Post, error) {
	var p Post
	err := database.DB.Get(&p, `
		INSERT INTO posts (user_email, content)
		VALUES ($1, $2)
		RETURNING id, user_email, content, created_at
	`, userEmail, content)
	return p, err
}

func ListAllPosts() ([]Post, error) {
	var posts []Post
	err := database.DB.Select(&posts, `
		SELECT id, user_email, content, created_at
		FROM posts
		ORDER BY created_at DESC
	`)
	return posts, err
}

func ListPostsByUser(email string) ([]Post, error) {
	var posts []Post
	err := database.DB.Select(&posts, `
		SELECT id, user_email, content, created_at
		FROM posts
		WHERE user_email = $1
		ORDER BY created_at DESC
	`, email)
	return posts, err
}

func UpdatePostByID(id int, content string) error {
	_, err := database.DB.Exec(`
		UPDATE posts SET content=$1 WHERE id=$2
	`, content, id)
	return err
}

func DeletePostByID(id int, email string) error {
	_, err := database.DB.Exec(`
		DELETE FROM posts
		WHERE id=$1 AND user_email=$2
	`, id, email)
	return err
}
