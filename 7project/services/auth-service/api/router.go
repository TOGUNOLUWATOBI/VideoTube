package api

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// SetupRouter configures the Gin router with all the API endpoints.
func SetupRouter(db *gorm.DB, jwtSecret string) *gin.Engine {
	r := gin.Default()

	// Create a new handler instance
	h := NewHandler(db, jwtSecret)

	// Group routes under /api/v1/auth
	authRoutes := r.Group("/api/v1/auth")
	authRoutes.POST("/signup", h.SignUp)
	authRoutes.POST("/login", h.Login)

	return r
}
