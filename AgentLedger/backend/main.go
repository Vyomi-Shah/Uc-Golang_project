package main

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	// Create a Gin router with default middleware.
	router := gin.Default()

	// Define the health-check endpoint.
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "success",
			"message": "AgentLedger backend is running!",
		})
	})

	// Start the server on port 8080.
	if err := router.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
