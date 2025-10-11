package api
 
import (
	"net/http"
	"time"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"auth/auth"
	"auth/models"
)
 
// Handler holds the dependencies for the API handlers.
type Handler struct {
	DB        *gorm.DB
	JWTSecret string
}
 
// NewHandler creates a new Handler instance.
func NewHandler(db *gorm.DB, jwtSecret string) *Handler {
	return &Handler{
		DB:        db,
		JWTSecret: jwtSecret,
	}
}
 
type SignUpInput struct {
	Username string `json:"username" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
}
 
// SignUp handles user registration.
func (h *Handler) SignUp(c *gin.Context) {
	var input SignUpInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
 
	user := models.User{
		Username: input.Username,
		Email:    input.Email,
	}
 
	if err := user.SetPassword(input.Password); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to hash password"})
		return
	}
 
	if result := h.DB.Create(&user); result.Error != nil {
		c.JSON(http.StatusConflict, gin.H{"error": "User with this email or username already exists"})
		return
	}
 
	c.JSON(http.StatusCreated, gin.H{"message": "User created successfully", "user_id": user.ID})
}
 
type LoginInput struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}
 
type LoginResponse struct {
	AccessToken string `json:"access_token"`
	ExpiresAt   int64  `json:"expires_at"`
}
 
// Login handles user authentication and issues a JWT.
func (h *Handler) Login(c *gin.Context) {
	var input LoginInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
 
	var user models.User
	if result := h.DB.Where("email = ?", input.Email).First(&user); result.Error != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
		return
	}
 
	if !user.CheckPassword(input.Password) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
		return
	}
 
	// Generate JWT
	expirationTime := time.Now().Add(24 * time.Hour)
	tokenString, err := auth.GenerateJWT(user.ID, h.JWTSecret, expirationTime)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
		return
	}
 
	c.JSON(http.StatusOK, LoginResponse{
		AccessToken: tokenString,
		ExpiresAt:   expirationTime.Unix(),
	})
}

