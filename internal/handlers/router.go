package handlers

import (
	"github.com/alamin-alshaharia/go_todo/config"
	"github.com/alamin-alshaharia/go_todo/internal/middleware"
	"github.com/gin-gonic/gin"
)

func SetupRouter(cfg *config.Config) *gin.Engine {
	r := gin.Default()

	// Public routes
	r.POST("/auth/signup", Signup(cfg))
	r.POST("/auth/login", middleware.CreateRateLimiter(), Login(cfg))
	r.GET("/auth/verify-email", VerifyEmail(cfg))
	r.POST("/auth/forgot-password", middleware.CreateRateLimiter(), ForgotPassword(cfg))
	r.POST("/auth/reset-password", ResetPassword(cfg))
	// Protected routes
	protected := r.Group("/")
	protected.Use(middleware.AuthMiddleware(cfg))
	{
		protected.POST("/todos", CreateTodo(cfg))
		protected.GET("/todos", GetAllTodos(cfg))
		protected.GET("/todos/:id", GetOneTodo) // add auth if needed
		protected.PUT("/todos/:id", UpdateTodo)
		protected.DELETE("/todos/:id", DeleteTodo)
	}

	return r
}
