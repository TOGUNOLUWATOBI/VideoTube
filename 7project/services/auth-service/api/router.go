package api

import (
	"github.com/gin-gonic/gin"
	"github.com/gin-contrib/cors"
	"github.com/gin-contrib/secure"
	"gorm.io/gorm"
	"auth/middleware"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	_ "auth/docs"
)

// SetupRouter configures the Gin router with all the API endpoints.
func SetupRouter(db *gorm.DB, jwtSecret string) *gin.Engine {
	r := gin.Default()

	// CORS configuration
	config := cors.DefaultConfig()
	config.AllowOrigins = []string{"http://localhost:3000", "http://localhost:8080"}
	config.AllowCredentials = true
	config.AllowHeaders = []string{"Origin", "Content-Length", "Content-Type", "Authorization"}
	r.Use(cors.New(config))

	// Security middleware
	secureConfig := secure.DefaultConfig()
	secureConfig.FrameDeny = true
	secureConfig.ContentTypeNosniff = true
	secureConfig.BrowserXssFilter = true
	secureConfig.ContentSecurityPolicy = "default-src 'self'"
	secureConfig.SSLRedirect = false // Allow HTTP in development
	r.Use(secure.New(secureConfig))

	// Create a new handler instance
	h := NewHandler(db, jwtSecret)

	// Public routes under /api/v1/auth
	authRoutes := r.Group("/api/v1/auth")
	authRoutes.POST("/signup", h.SignUp)
	authRoutes.POST("/login", h.Login)
	authRoutes.POST("/verify-email", h.VerifyEmail)
	authRoutes.POST("/forgot-password", h.ForgotPassword)
	authRoutes.POST("/reset-password", h.ResetPassword)
	
	// Refresh token route with specific middleware
	refreshRoutes := authRoutes.Group("/")
	refreshRoutes.Use(middleware.RefreshTokenMiddleware(jwtSecret))
	refreshRoutes.POST("/refresh", h.RefreshToken)

	// Health check endpoint
	authRoutes.GET("/healthz", h.HealthCheck)

	// OAuth routes
	authRoutes.GET("/google/login", h.GoogleLogin)
	authRoutes.GET("/google/callback", h.GoogleCallback)
	authRoutes.GET("/microsoft/login", h.MicrosoftLogin)
	authRoutes.GET("/microsoft/callback", h.MicrosoftCallback)

	// Protected routes
	protected := authRoutes.Group("/")
	protected.Use(middleware.AuthMiddleware(jwtSecret))
	protected.GET("/profile", h.GetProfile)
	protected.PUT("/profile", h.UpdateProfile)
	protected.POST("/resend-verification", h.ResendVerification)

	// Swagger documentation
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	return r
}
