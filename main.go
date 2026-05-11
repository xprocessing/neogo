package main

import (
	"neogo/config"
	"neogo/handlers"
	"neogo/middleware"
	"neogo/models"

	"github.com/gin-gonic/gin"
)

func main() {
	// Load configuration
	cfg := config.LoadConfig()

	// Initialize database
	config.InitDB(cfg)

	// Auto migrate tables
	config.DB.AutoMigrate(&models.User{})

	// Create Gin router
	r := gin.Default()

	// Root route
	r.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "Welcome to Neogo API",
			"endpoints": gin.H{
				"POST /api/register": "User registration",
				"POST /api/login":    "User login",
				"GET  /api/profile":  "Get user profile (requires auth)",
			},
		})
	})

	// Public routes
	api := r.Group("/api")
	{
		api.POST("/register", handlers.Register)
		api.POST("/login", handlers.Login)
	}

	// Protected routes
	protected := api.Group("")
	protected.Use(middleware.AuthRequired())
	{
		protected.GET("/profile", handlers.GetProfile)
	}

	// Start server
	r.Run(":8080")
}
