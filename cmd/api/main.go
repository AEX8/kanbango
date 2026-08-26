package main

import (
	"log"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default() // includes logger + recovery middleware out of the box

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	log.Println("listening on :8080")
	if err := router.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}