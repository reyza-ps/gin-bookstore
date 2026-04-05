package database

import (
	"github.com/reyza-ps/gin-bookstore/models"
	"gorm.io/gorm"
)

func SeedBooks(db *gorm.DB) error {
	books := []models.Book{
		{Title: "1984", Author: "George Orwell", Description: "Dystopian novel about the future."},
		{Title: "The Great Gatsby", Author: "F. Scott Fitzgerald", Description: "Narrative on the American dreams."},
	}

	for _, book := range books {
		err := db.FirstOrCreate(&book, models.Book{Title: book.Title}).Error
		if err != nil {
			return err
		}
	}

	return nil
}
