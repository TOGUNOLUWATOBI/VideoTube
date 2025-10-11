package api

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// SetupRouter configures the Gin router with all the API endpoints.
func SetupRouter(db *gorm.DB, jwtSecret string) *gin.Engine {
	r := gin.Default()

	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// Create a new handler instance
	h := NewHandler(db, jwtSecret)

	// Group routes under /api/v1/auth
	authRoutes := r.Group("/api/v1/auth")
	authRoutes.POST("/signup", h.SignUp)
	authRoutes.POST("/login", h.Login)

	// Health check endpoint
	authRoutes.GET("/healthz", h.HealthCheck)

	// OAuth routes
	authRoutes.GET("/google/login", h.GoogleLogin)
	authRoutes.GET("/google/callback", h.GoogleCallback)
	authRoutes.GET("/microsoft/login", h.MicrosoftLogin)
	authRoutes.GET("/microsoft/callback", h.MicrosoftCallback)

	return r
}
