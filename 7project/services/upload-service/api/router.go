package api

import (
	"github.com/gin-contrib/cors"
	"github.com/gin-contrib/secure"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"upload/config"
	"upload/controllers"
	"upload/middleware"
	"upload/repositories"
	"upload/services"

	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	_ "upload/docs"
)

// SetupRouter configures the Gin router with all the API endpoints
func SetupRouter(db *gorm.DB, cfg *config.Config) *gin.Engine {
	r := gin.Default()

	// CORS configuration
	corsConfig := cors.DefaultConfig()
	corsConfig.AllowOrigins = []string{"http://localhost:3000", "http://localhost:8080"}
	corsConfig.AllowCredentials = true
	corsConfig.AllowHeaders = []string{"Origin", "Content-Length", "Content-Type", "Authorization", "X-Webhook-Signature"}
	corsConfig.AllowMethods = []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}
	r.Use(cors.New(corsConfig))

	// Security middleware
	secureConfig := secure.DefaultConfig()
	secureConfig.FrameDeny = true
	secureConfig.ContentTypeNosniff = true
	secureConfig.BrowserXssFilter = true
	secureConfig.ContentSecurityPolicy = "default-src 'self'"
	secureConfig.SSLRedirect = false // Allow HTTP in development
	r.Use(secure.New(secureConfig))

	// Set max multipart memory (for file uploads)
	r.MaxMultipartMemory = cfg.MaxFileSize

	// Initialize repositories
	videoRepo := repositories.NewVideoRepository(db)
	transcodeRepo := repositories.NewTranscodeJobRepository(db)

	// Initialize services
	storageService, err := services.NewStorageService(cfg)
	if err != nil {
		panic("Failed to initialize storage service: " + err.Error())
	}

	transcoderService, err := services.NewTranscoderService(cfg.GoogleProjectID, cfg.TranscoderLocation)
	if err != nil {
		panic("Failed to initialize transcoder service: " + err.Error())
	}

	uploadService := services.NewUploadService(videoRepo, transcodeRepo, storageService, transcoderService, cfg)
	webhookService := services.NewWebhookService(transcodeRepo, videoRepo, storageService)

	// Initialize controllers
	uploadController := controllers.NewUploadController(uploadService)
	webhookController := controllers.NewWebhookController(webhookService, cfg)

	// API routes
	api := r.Group("/api/v1/upload")

	// Public routes
	api.GET("/healthz", uploadController.HealthCheck)

	// Webhook routes (no auth required, but signature verified)
	api.POST("/webhook/transcoding", webhookController.HandleTranscodingWebhook)

	// Protected routes (require authentication)
	protected := api.Group("/")
	protected.Use(middleware.AuthMiddleware(cfg.JWTSecret))
	{
		// Video upload and management
		protected.POST("/video", uploadController.UploadVideo)
		protected.GET("/video/:id", uploadController.GetVideo)
		protected.GET("/videos", uploadController.GetUserVideos)
		protected.DELETE("/video/:id", uploadController.DeleteVideo)
	}

	// Swagger documentation
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	return r
}
