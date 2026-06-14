package main

import (
	"log"
	"os"
	"portfolio-server/config"
	"portfolio-server/middleware"
	"portfolio-server/modules/auth"
	"portfolio-server/modules/project"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"golang.org/x/crypto/bcrypt"
)

func main() {
	// 1. Load Environmental Variables BEFORE configuring anything else
	err := godotenv.Load()
	if err != nil {
		log.Println("Warning: No .env file found, fetching parameters from system variables")
	}

	// 2. Connect to DB
	config.ConnectDB()

	// 3. Run Database Seeder
	seedAdminUser()

	// 4. Auto Migrate Module Tables
	config.DB.AutoMigrate(&project.Project{})

	// 5. Dependency Injection for Projects
	projectRepo := project.NewRepository(config.DB)
	projectService := project.NewService(projectRepo)
	projectHandler := project.NewHandler(projectService)

	// 6. Setup Routing
	r := gin.Default()

	// Public Routes
	r.POST("/api/auth/login", auth.LoginHandler)

	// Protected Routes (Admin Role Required)
	protected := r.Group("/api/projects")
	protected.Use(middleware.RequireAdmin())
	{
		protected.POST("", projectHandler.Create)
		protected.GET("", projectHandler.GetAll)
		protected.GET("/:id", projectHandler.GetByID)
		protected.PUT("/:id", projectHandler.Update)
		protected.DELETE("/:id", projectHandler.Delete)
	}

	// Dynamic fallback binding port setup
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server running on port %s", port)
	r.Run(":" + port)
}

func seedAdminUser() {
	var count int64
	config.DB.Model(&config.User{}).Where("role = ?", "admin").Count(&count)

	if count == 0 {
		hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
		admin := config.User{
			Email:    "admin@example.com",
			Password: string(hashedPassword),
			Role:     "admin",
		}
		config.DB.Create(&admin)
		log.Println("--- Admin user seeded successfully! (admin@example.com / admin123) ---")
	}
}
