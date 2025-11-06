package api

import (
	"github.com/gin-contrib/cors"
	"github.com/gin-contrib/secure"
	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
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

	// Add Prometheus metrics middleware
	r.Use(middleware.PrometheusMiddleware("upload-service"))

	// CORS configuration
	corsConfig := cors.DefaultConfig()
	corsConfig.AllowOrigins = []string{
		"http://localhost:3000",
		"http://localhost:5173",
		"http://localhost:8080",
		"https://storage.googleapis.com",
		"https://storage.cloud.google.com",
		"https://videotube-frontend-prod.storage.googleapis.com",
		"http://videotube-frontend-prod.storage.googleapis.com",
	}
	corsConfig.AllowCredentials = true
	corsConfig.AllowHeaders = []string{"Origin", "Content-Length", "Content-Type", "Authorization"}
	corsConfig.AllowMethods = []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}
	r.Use(cors.New(corsConfig))

	// Security middleware
	secureConfig := secure.DefaultConfig()
	secureConfig.FrameDeny = true
	secureConfig.ContentTypeNosniff = true
	secureConfig.BrowserXssFilter = true
	secureConfig.ContentSecurityPolicy = "default-src 'self'"
	secureConfig.SSLRedirect = false // Disable HTTPS redirect to allow HTTP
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

	transcoderService, err := services.NewTranscoderService(cfg.GoogleProjectID, cfg.TranscoderLocation, "")
	if err != nil {
		panic("Failed to initialize transcoder service: " + err.Error())
	}

	uploadService := services.NewUploadService(videoRepo, transcodeRepo, storageService, transcoderService, cfg)

	// Initialize controllers
	uploadController := controllers.NewUploadController(uploadService)

	// API routes
	api := r.Group("/api/v1/upload")

	// Public routes
	api.GET("/healthz", uploadController.HealthCheck)
	api.GET("/public-videos", uploadController.GetPublicVideos)

	// Routes with optional authentication (processes token if present)
	optionalAuth := api.Group("/")
	optionalAuth.Use(middleware.OptionalAuthMiddleware(cfg.JWTSecret))
	{
		optionalAuth.GET("/video/:id/stream-urls", uploadController.GetVideoStreamURLs)
	}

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

	// Prometheus metrics endpoint
	r.GET("/metrics", gin.WrapH(promhttp.Handler()))

	return r
}
