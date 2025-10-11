package api

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"time"

	"auth/auth"
	"auth/config"
	"auth/models"

	"github.com/gin-gonic/gin"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	"golang.org/x/oauth2/microsoft"
)

const oauthStateCookieName = "oauthstate"

func getGoogleOAuthConfig(cfg *config.Config) *oauth2.Config {
	return &oauth2.Config{
		ClientID:     cfg.GoogleClientID,
		ClientSecret: cfg.GoogleClientSecret,
		RedirectURL:  cfg.GoogleRedirectURL,
		Scopes:       []string{"https://www.googleapis.com/auth/userinfo.email", "https://www.googleapis.com/auth/userinfo.profile"},
		Endpoint:     google.Endpoint,
	}
}

func getMicrosoftOAuthConfig(cfg *config.Config) *oauth2.Config {
	return &oauth2.Config{
		ClientID:     cfg.MicrosoftClientID,
		ClientSecret: cfg.MicrosoftClientSecret,
		RedirectURL:  cfg.MicrosoftRedirectURL,
		Scopes:       []string{"openid", "profile", "email", "User.Read"},
		Endpoint:     microsoft.AzureADEndpoint("common"),
	}
}

// @Summary Google OAuth Login
// @Description Redirects to Google OAuth login page
// @Tags OAuth
// @Produce json
// @Success 307 {string} string "Redirect"
// @Router /api/v1/auth/google/login [get]
func (h *Handler) GoogleLogin(c *gin.Context) {
	fmt.Println("GoogleLogin called")
	cfg, err := config.Load()
	fmt.Println("Config loaded")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load configuration"})
		return
	}
	if cfg.GoogleClientID == "" || cfg.GoogleClientSecret == "" || cfg.GoogleRedirectURL == "" {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Google OAuth configuration is missing or invalid"})
		return
	}
	fmt.Println("Config validated")
	googleOAuthConfig := getGoogleOAuthConfig(cfg)
	state := generateStateOauthCookie(c.Writer)
	url := googleOAuthConfig.AuthCodeURL(state)
	c.Redirect(http.StatusTemporaryRedirect, url)
}

// @Summary Google OAuth Callback
// @Description Handles Google OAuth callback and returns JWT
// @Tags OAuth
// @Produce json
// @Success 200 {object} LoginResponse
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /api/v1/auth/google/callback [get]
func (h *Handler) GoogleCallback(c *gin.Context) {
	state, err := c.Cookie(oauthStateCookieName)
	if err != nil || c.Query("state") != state {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid state parameter"})
		return
	}

	cfg, err := config.Load()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load configuration"})
		return
	}

	googleOAuthConfig := getGoogleOAuthConfig(cfg)
	token, err := googleOAuthConfig.Exchange(context.Background(), c.Query("code"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to exchange token"})
		return
	}

	response, err := http.Get("https://www.googleapis.com/oauth2/v2/userinfo?access_token=" + token.AccessToken)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get user info"})
		return
	}
	defer response.Body.Close()

	contents, err := ioutil.ReadAll(response.Body)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to read user info"})
		return
	}

	var userInfo struct {
		ID      string `json:"id"`
		Email   string `json:"email"`
		Name    string `json:"name"`
		Picture string `json:"picture"`
	}
	if err := json.Unmarshal(contents, &userInfo); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to parse user info"})
		return
	}

	var user models.User
	if result := h.DB.Where("provider = ? AND provider_id = ?", "google", userInfo.ID).First(&user); result.Error != nil {
		// User not found, create a new one
		newUser := models.User{
			Username:   userInfo.Name,
			Email:      userInfo.Email,
			AvatarURL:  userInfo.Picture,
			Provider:   "google",
			ProviderID: userInfo.ID,
		}

		if result := h.DB.Create(&newUser); result.Error != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create user"})
			return
		}
		user = newUser
	}

	// Generate JWT
	expirationTime := time.Now().Add(24 * time.Hour)
	jwtToken, err := auth.GenerateJWT(user.ID, h.JWTSecret, expirationTime)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
		return
	}

	c.JSON(http.StatusOK, LoginResponse{
		AccessToken: jwtToken,
		ExpiresAt:   expirationTime.Unix(),
	})
}

// @Summary Microsoft OAuth Login
// @Description Redirects to Microsoft OAuth login page
// @Tags OAuth
// @Produce json
// @Success 307 {string} string "Redirect"
// @Router /api/v1/auth/microsoft/login [get]
func (h *Handler) MicrosoftLogin(c *gin.Context) {
	cfg, err := config.Load()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load configuration"})
		return
	}
	if cfg.MicrosoftClientID == "" || cfg.MicrosoftClientSecret == "" || cfg.MicrosoftRedirectURL == "" {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Microsoft OAuth configuration is missing or invalid"})
		return
	}
	microsoftOAuthConfig := getMicrosoftOAuthConfig(cfg)
	state := generateStateOauthCookie(c.Writer)
	url := microsoftOAuthConfig.AuthCodeURL(state)
	c.Redirect(http.StatusTemporaryRedirect, url)
}

// @Summary Microsoft OAuth Callback
// @Description Handles Microsoft OAuth callback and returns JWT
// @Tags OAuth
// @Produce json
// @Success 200 {object} LoginResponse
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /api/v1/auth/microsoft/callback [get]
func (h *Handler) MicrosoftCallback(c *gin.Context) {
	state, err := c.Cookie(oauthStateCookieName)
	if err != nil || c.Query("state") != state {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid state parameter"})
		return
	}

	cfg, err := config.Load()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load configuration"})
		return
	}

	microsoftOAuthConfig := getMicrosoftOAuthConfig(cfg)
	token, err := microsoftOAuthConfig.Exchange(context.Background(), c.Query("code"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to exchange token"})
		return
	}

	client := microsoftOAuthConfig.Client(context.Background(), token)
	response, err := client.Get("https://graph.microsoft.com/v1.0/me")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get user info"})
		return
	}
	defer response.Body.Close()

	contents, err := ioutil.ReadAll(response.Body)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to read user info"})
		return
	}

	var userInfo struct {
		ID                string `json:"id"`
		UserPrincipalName string `json:"userPrincipalName"`
		DisplayName       string `json:"displayName"`
	}
	if err := json.Unmarshal(contents, &userInfo); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to parse user info"})
		return
	}

	var user models.User
	if result := h.DB.Where("provider = ? AND provider_id = ?", "microsoft", userInfo.ID).First(&user); result.Error != nil {
		// User not found, create a new one
		newUser := models.User{
			Username:   userInfo.DisplayName,
			Email:      userInfo.UserPrincipalName,
			Provider:   "microsoft",
			ProviderID: userInfo.ID,
		}

		if result := h.DB.Create(&newUser); result.Error != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create user"})
			return
		}
		user = newUser
	}

	// Generate JWT
	expirationTime := time.Now().Add(24 * time.Hour)
	jwtToken, err := auth.GenerateJWT(user.ID, h.JWTSecret, expirationTime)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
		return
	}

	c.JSON(http.StatusOK, LoginResponse{
		AccessToken: jwtToken,
		ExpiresAt:   expirationTime.Unix(),
	})
}

func generateStateOauthCookie(w http.ResponseWriter) string {
	b := make([]byte, 16)
	rand.Read(b)
	state := base64.URLEncoding.EncodeToString(b)
	cookie := &http.Cookie{
		Name:     oauthStateCookieName,
		Value:    state,
		Expires:  time.Now().Add(10 * time.Minute),
		HttpOnly: true,
	}
	http.SetCookie(w, cookie)
	return state
}
