package main
 
import (
	"log"
 
	"auth/api"
	"auth/config"
	"auth/database"
	"github.com/joho/godotenv"
)
 
func main() {
	// Load .env file for local development. In production, env vars are set by the environment.
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found, using environment variables")
	}

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}
 
	// Initialize database connection
	db, err := database.Init(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
 
	// Setup and run the server
	router := api.SetupRouter(db, cfg.JWTSecret)
	log.Printf("Auth service starting on port %s", cfg.Port)
	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

