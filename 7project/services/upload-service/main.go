// @title Upload Service API
// @version 1.0
// @description Video upload and transcoding service for the streaming platform
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://localhost:8082/support
// @contact.email support@videostream.com

// @license.name MIT
// @license.url https://opensource.org/licenses/MIT

// @host localhost:8082

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token.

package main

//go:generate swag init --parseDependency

import (
	"context"
	"fmt"
	"log"
	"time"

	"upload/api"
	"upload/config"
	"upload/database"
	"upload/repositories"
	"upload/services"

	"github.com/joho/godotenv"
)

func main() {
	// Load .env file if it exists
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Connect to database
	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Initialize repositories for the poller
	videoRepo := repositories.NewVideoRepository(db)
	transcodeRepo := repositories.NewTranscodeJobRepository(db)

	// Initialize services for the poller
	storageService, err := services.NewStorageService(cfg)
	if err != nil {
		log.Fatalf("Failed to initialize storage service: %v", err)
	}

	transcoderService, err := services.NewTranscoderService(cfg.GoogleProjectID, cfg.TranscoderLocation, cfg.GoogleCredentialsPath)
	if err != nil {
		log.Fatalf("Failed to initialize transcoder service: %v", err)
	}

	// Start job poller in background (checks every 30 seconds)
	poller := services.NewJobPollerService(transcodeRepo, videoRepo, transcoderService, storageService, 30*time.Second)
	ctx := context.Background()
	go poller.Start(ctx)
	log.Println("Job poller started (checking every 30 seconds)")

	// Setup router
	router := api.SetupRouter(db, cfg)

	// Start server
	addr := fmt.Sprintf(":%s", cfg.Port)
	log.Printf("Upload service starting on %s", addr)
	log.Printf("Swagger documentation available at http://localhost:%s/swagger/index.html", cfg.Port)

	if err := router.Run(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
