package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// create Book Struct
type Book struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Price    int    `json:"price"`
	SubTitle string `json:"sub_title"`
}

func postBookHandler(c *gin.Context) {
	var book Book
	err := c.ShouldBindJSON(&book)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"id":        book.ID,
		"title":     book.Title,
		"price":     book.Price,
		"sub_title": book.SubTitle,
	})
}

func main() {
	r := gin.Default()
	r.POST("/books", postBookHandler)

	r.Run() // listen and serve on 0.0.0.0:8080
}
