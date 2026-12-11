package main

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.New()
	router.Use(gin.Logger())
	router.Use(gin.Recovery())

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "service": "auth-service"})
	})

	log.Println("Starting auth-service on :8081")

	if err := router.Run(":8085"); err != nil {
		log.Fatalf("Failed to start auth-service: %v", err)
	}
}
