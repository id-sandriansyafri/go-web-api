package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func paramsInPathHandler(c *gin.Context) {
	name := c.Param("name")
	c.String(http.StatusOK, "Hello %s", name)
}

func main() {
	router := gin.Default()
	router.GET("/ping/:name", paramsInPathHandler)
	router.Run() // listen and serve on 0.0.0.0:8080
}
