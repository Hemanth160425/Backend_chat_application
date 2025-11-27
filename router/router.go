package router

import (
	"time"

	handlers "example.com/first-server/handler"
	"example.com/first-server/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {

	// We use gin.New() so we can attach OUR own custom logging + recovery
	r := gin.New()

	// Global middlewares
	r.Use(middleware.RateLimit(100, time.Minute))
	r.Use(middleware.TraceID())  // adds trace_id to context + response header
	r.Use(middleware.Logging())  // colorful dev logs
	r.Use(middleware.Recovery()) // prevents server crash on panic

	// -----------------------
	// PUBLIC ROUTES
	// -----------------------
	r.GET("/health", handlers.HealthHandler)
	r.GET("/ready", handlers.ReadyHandler)

	r.POST("/register", middleware.RateLimit(10, time.Minute), handlers.RegisterHandler)
	r.POST("/login", middleware.RateLimit(10, time.Minute), handlers.LoginHandler)

	// -----------------------
	// PROTECTED ROUTES
	// -----------------------
	auth := r.Group("/")
	auth.Use(middleware.AuthMiddleware()) // JWT required

	// profile
	auth.GET("/profile", handlers.GetProfile)
	auth.PUT("/profile", handlers.UpdateProfile)

	// posts
	auth.POST("/posts", handlers.CreatePost)
	auth.GET("/posts", handlers.GetPosts)
	auth.PUT("/posts/:id", handlers.UpdatePost)
	auth.DELETE("/posts/:id", handlers.DeletePost)

	// todos
	auth.POST("/todos", handlers.CreateTodo)
	auth.GET("/todos", handlers.GetTodos)
	auth.PUT("/todos/:id", handlers.UpdateTodo)
	auth.DELETE("/todos/:id", handlers.DeleteTodo)

	// messages
	auth.POST("/messages", handlers.SendMessage)
	auth.GET("/messages", handlers.GetMessages)

	return r
}
