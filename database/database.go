package database

import (
	"fmt"
	"log"

	"github.com/reyza-ps/gin-bookstore/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Connect() {
	var err error
	dsn := "host=localhost user=reyzapermanasaputra password=1234567890 dbname=bookstore port=5432 sslmode=disable"
	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database", err)
	}
	fmt.Println("Database connection established")

	DB.AutoMigrate(&models.Book{})

	if err := SeedBooks(DB); err != nil {
		log.Fatal("Failed to seed books", err)
	}
}
