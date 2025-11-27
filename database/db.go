package database

import (
	"log"

	"example.com/first-server/config"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

var DB *sqlx.DB

func Connect(cfg config.Config) {
	var err error
	DB, err = sqlx.Connect("postgres", cfg.DSN)
	if err != nil {
		log.Fatal("Failed to connect DB:", err)
	}
	log.Println("Connected to PostgreSQL")
}
