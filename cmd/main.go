package main

import (
	"log"
	"testcrud/internal/config"
	"testcrud/internal/database"
	"testcrud/internal/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf(" Failed to load config: %v", err)
	}

	gin.SetMode(cfg.GinMode)

	if err := database.ConnectDB(cfg.DatabaseURL); err != nil {
		log.Fatalf(" Failed to connect database: %v", err)
	}

	r := gin.Default()
	routes.SetupRoutes(r)

	log.Printf(" Server starting on port %s", cfg.AppPort)
	if err := r.Run(":" + cfg.AppPort); err != nil {
		log.Fatalf(" Failed to start server: %v", err)
	}
}