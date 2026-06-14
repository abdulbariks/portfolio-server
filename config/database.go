package config

import (
	"fmt"
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

type User struct {
	gorm.Model
	Email    string `gorm:"unique;not null"`
	Password string `gorm:"not null"`
	Role     string `gorm:"default:'user'"` // 'admin' or 'user'
}

func ConnectDB() {
	// Adjust connection string parameters as needed
	dsn := "host=localhost user=postgres password=yourpassword dbname=modular_db port=5432 sslmode=disable"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	fmt.Println("Database connected successfully.")

	// Auto Migrate Global Models
	db.AutoMigrate(&User{})
	DB = db
}
