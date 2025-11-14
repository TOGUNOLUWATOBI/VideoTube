package api

import (
	"auth/config"
	"auth/controllers"
	_ "auth/docs"
	"auth/middleware"
	"auth/repositories"
	"auth/services"
	"github.com/gin-contrib/cors"
	"github.com/gin-contrib/secure"
	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"gorm.io/gorm"
)

// SetupRouter configures the Gin router with all the API endpoints.
func SetupRouter(db *gorm.DB, jwtSecret string) *gin.Engine {
	r := gin.Default()

	// Add Prometheus metrics middleware
	r.Use(middleware.PrometheusMiddleware("auth-service"))

	// Load configuration - use default values for testing if env vars are not set
	cfg, err := config.Load()
	if err != nil {
		// Use default config for testing
		cfg = &config.Config{
			Port:                  "8081",
			DatabaseURL:           "sqlite://:memory:",
			JWTSecret:             "testsecret",
			GoogleClientID:        "test-google-client-id",
			GoogleClientSecret:    "test-google-client-secret",
			GoogleRedirectURL:     "http://localhost:5173/oauth-callback",
			MicrosoftClientID:     "test-microsoft-client-id",
			MicrosoftClientSecret: "test-microsoft-client-secret",
			MicrosoftRedirectURL:  "http://localhost:5173/oauth-callback",
			SMTPHost:              "localhost",
			SMTPPort:              "587",
			SMTPUsername:          "test@example.com",
			SMTPPassword:          "testpassword",
			SMTPFrom:              "test@example.com",
			FrontendURL:           "http://localhost:5173",
		}
	}

	// CORS configuration
	corsConfig := cors.DefaultConfig()
	corsConfig.AllowOrigins = []string{
		"http://localhost:3000",
		"http://localhost:5173",
		"http://localhost:8080",
		"http://localhost:8081",
		"https://storage.googleapis.com",
		"https://storage.cloud.google.com",
		"https://videotube-frontend-prod.storage.googleapis.com",
		"http://videotube-frontend-prod.storage.googleapis.com",
		"https://34.117.37.142.nip.io",
		"http://34.117.37.142.nip.io",
		"https://accounts.google.com",
		"https://login.microsoftonline.com",
	}
	corsConfig.AllowCredentials = true
	corsConfig.AllowHeaders = []string{"Origin", "Content-Length", "Content-Type", "Authorization"}
	corsConfig.AllowMethods = []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}
	r.Use(cors.New(corsConfig))

	// Security middleware
	secureConfig := secure.DefaultConfig()
	secureConfig.FrameDeny = false // Allow OAuth redirects
	secureConfig.ContentTypeNosniff = true
	secureConfig.BrowserXssFilter = true
	secureConfig.ContentSecurityPolicy = "" // Disable CSP for OAuth compatibility
	secureConfig.SSLRedirect = false        // Allow HTTP in development
	r.Use(secure.New(secureConfig))

	// Initialize dependencies
	userRepo := repositories.NewUserRepository(db)
	emailService := services.NewEmailService(cfg)
	authService := services.NewAuthService(userRepo, emailService, jwtSecret)
	oauthService := services.NewOAuthService(userRepo, jwtSecret)

	// Initialize controllers
	authController := controllers.NewAuthController(authService)
	oauthController := controllers.NewOAuthController(authService, oauthService, cfg)

	// Public routes under /api/v1/auth
	authRoutes := r.Group("/api/v1/auth")
	authRoutes.POST("/signup", authController.SignUp)
	authRoutes.POST("/login", authController.Login)
	authRoutes.POST("/verify-email", authController.VerifyEmail)
	authRoutes.POST("/forgot-password", authController.ForgotPassword)
	authRoutes.POST("/reset-password", authController.ResetPassword)

	// Refresh token route with specific middleware
	refreshRoutes := authRoutes.Group("/")
	refreshRoutes.Use(middleware.RefreshTokenMiddleware(jwtSecret))
	refreshRoutes.POST("/refresh", authController.RefreshToken)

	// Health check endpoint
	authRoutes.GET("/healthz", authController.HealthCheck)

	// Protected routes with auth middleware
	protectedRoutes := authRoutes.Group("/")
	protectedRoutes.Use(middleware.AuthMiddleware(jwtSecret))
	protectedRoutes.GET("/profile", authController.GetProfile)
	protectedRoutes.PUT("/profile", authController.UpdateProfile)
	protectedRoutes.POST("/resend-verification", authController.ResendVerification)

	// OAuth routes
	authRoutes.GET("/google/login", oauthController.GoogleLogin)
	authRoutes.POST("/google/callback", oauthController.GoogleCallback)
	authRoutes.GET("/microsoft/login", oauthController.MicrosoftLogin)
	authRoutes.POST("/microsoft/callback", oauthController.MicrosoftCallback)

	// Swagger documentation
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// Prometheus metrics endpoint
	r.GET("/metrics", gin.WrapH(promhttp.Handler()))

	return r
}
