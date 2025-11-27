package main

import (
	"log"

	"example.com/first-server/config"
	"example.com/first-server/database"
	"example.com/first-server/middleware"
	"example.com/first-server/router"
	"example.com/first-server/cache"
)

func main() {
	// Load all env config
	cfg := config.Load()

	// Set JWT key
	middleware.SetJWTKey(cfg.JWT)

	// Connect DB
	database.Connect(cfg)

	cache.ConnectRedis("localhost:6379")


	if err := database.RunMigrations(); err != nil {
		log.Fatal("Migration error:", err)
	}

	// Setup router
	r := router.SetupRouter()

	// Start server
	r.Run(":" + cfg.Port)
}
