package main

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

// create Book Struct
type Book struct {
	ID       string `json:"id" binding:"required"`
	Title    string `json:"title" binding:"required"`
	Price    int    `json:"price" binding:"required,numeric"`
	SubTitle string `json:"sub_title"`
}

func postBookHandler(c *gin.Context) {
	var book Book
	err := c.ShouldBindJSON(&book)

	errorMessages := []string{}

	if err != nil {
		for _, e := range err.(validator.ValidationErrors) {
			errorMessage := fmt.Sprintf("Error on field %s, condition: %s", e.Field(), e.ActualTag())
			errorMessages = append(errorMessages, errorMessage)
		}
		c.JSON(http.StatusBadRequest, gin.H{
			"error": errorMessages,
		})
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
	v1 := r.Group("/v1")

	v1.POST("/books", postBookHandler)

	r.Run() // listen and serve on 0.0.0.0:8080
}
