package main

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	// Initialize a router with default Logger and Recovery middleware
	r := gin.Default()

	// Liveness probe
	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// Start the server on localhost:8080
	if err := r.Run(); err != nil {
		log.Fatalf("failed to run server: %v", err)
	}
}
