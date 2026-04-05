package main

import(
	"github.com/gin-gonic/gin"
	"github.com/reyza-ps/gin-bookstore/controllers"
	"github.com/reyza-ps/gin-bookstore/database"
)

func main() {
	router := gin.Default()

	database.Connect()

	router.GET("/books", controllers.GetBooks)
	router.GET("/books/:id", controllers.GetBook)
	router.POST("/books", controllers.CreateBook)
	router.PUT("/books/:id", controllers.UpdateBook)
	router.DELETE("/books/:id", controllers.DeleteBook)

	router.Run(":8080")
}