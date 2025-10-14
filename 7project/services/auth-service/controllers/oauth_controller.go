package controllers

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"io/ioutil"
	"net/http"

	"auth/config"
	"auth/services"

	"github.com/gin-gonic/gin"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	"golang.org/x/oauth2/microsoft"
)

type OAuthController struct {
	authService  services.AuthService
	oauthService services.OAuthService
	config       *config.Config
}

func NewOAuthController(authService services.AuthService, oauthService services.OAuthService, cfg *config.Config) *OAuthController {
	return &OAuthController{
		authService:  authService,
		oauthService: oauthService,
		config:       cfg,
	}
}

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

func generateStateOauthCookie(w http.ResponseWriter) string {
	var expiration = 3600 // 1 hour

	b := make([]byte, 16)
	rand.Read(b)
	state := base64.URLEncoding.EncodeToString(b)
	cookie := http.Cookie{Name: oauthStateCookieName, Value: state, MaxAge: expiration}
	http.SetCookie(w, &cookie)

	return state
}

// @Summary Google OAuth Login
// @Description Redirects to Google OAuth login page
// @Tags OAuth
// @Produce json
// @Success 307 {string} string "Redirect"
// @Router /api/v1/auth/google/login [get]
func (oc *OAuthController) GoogleLogin(c *gin.Context) {
	if oc.config.GoogleClientID == "" || oc.config.GoogleClientSecret == "" || oc.config.GoogleRedirectURL == "" {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Google OAuth configuration is missing or invalid"})
		return
	}

	googleOAuthConfig := getGoogleOAuthConfig(oc.config)
	state := generateStateOauthCookie(c.Writer)
	url := googleOAuthConfig.AuthCodeURL(state)
	c.Redirect(http.StatusTemporaryRedirect, url)
}

// @Summary Google OAuth Callback
// @Description Handles Google OAuth callback and returns JWT
// @Tags OAuth
// @Produce json
// @Success 200 {object} services.LoginResult
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /api/v1/auth/google/callback [get]
func (oc *OAuthController) GoogleCallback(c *gin.Context) {
	state, err := c.Cookie(oauthStateCookieName)
	if err != nil || c.Query("state") != state {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid state parameter"})
		return
	}

	googleOAuthConfig := getGoogleOAuthConfig(oc.config)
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

	content, err := ioutil.ReadAll(response.Body)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to read user info"})
		return
	}

	var userInfo map[string]interface{}
	if err := json.Unmarshal(content, &userInfo); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to parse user info"})
		return
	}

	email, _ := userInfo["email"].(string)
	name, _ := userInfo["name"].(string)
	avatarURL, _ := userInfo["picture"].(string)
	providerID, _ := userInfo["id"].(string)

	result, err := oc.oauthService.ProcessOAuthLogin("google", providerID, email, name, avatarURL)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

// @Summary Microsoft OAuth Login
// @Description Redirects to Microsoft OAuth login page
// @Tags OAuth
// @Produce json
// @Success 307 {string} string "Redirect"
// @Router /api/v1/auth/microsoft/login [get]
func (oc *OAuthController) MicrosoftLogin(c *gin.Context) {
	if oc.config.MicrosoftClientID == "" || oc.config.MicrosoftClientSecret == "" || oc.config.MicrosoftRedirectURL == "" {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Microsoft OAuth configuration is missing or invalid"})
		return
	}

	microsoftOAuthConfig := getMicrosoftOAuthConfig(oc.config)
	state := generateStateOauthCookie(c.Writer)
	url := microsoftOAuthConfig.AuthCodeURL(state)
	c.Redirect(http.StatusTemporaryRedirect, url)
}

// @Summary Microsoft OAuth Callback
// @Description Handles Microsoft OAuth callback and returns JWT
// @Tags OAuth
// @Produce json
// @Success 200 {object} services.LoginResult
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /api/v1/auth/microsoft/callback [get]
func (oc *OAuthController) MicrosoftCallback(c *gin.Context) {
	state, err := c.Cookie(oauthStateCookieName)
	if err != nil || c.Query("state") != state {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid state parameter"})
		return
	}

	microsoftOAuthConfig := getMicrosoftOAuthConfig(oc.config)
	token, err := microsoftOAuthConfig.Exchange(context.Background(), c.Query("code"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to exchange token"})
		return
	}

	// Get user info from Microsoft Graph API
	client := microsoftOAuthConfig.Client(context.Background(), token)
	response, err := client.Get("https://graph.microsoft.com/v1.0/me")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get user info"})
		return
	}
	defer response.Body.Close()

	content, err := ioutil.ReadAll(response.Body)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to read user info"})
		return
	}

	var userInfo map[string]interface{}
	if err := json.Unmarshal(content, &userInfo); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to parse user info"})
		return
	}

	email, _ := userInfo["mail"].(string)
	if email == "" {
		email, _ = userInfo["userPrincipalName"].(string)
	}
	name, _ := userInfo["displayName"].(string)
	providerID, _ := userInfo["id"].(string)

	// Microsoft Graph doesn't provide avatar URL directly, you need to make another request
	var avatarURL string
	photoResponse, err := client.Get("https://graph.microsoft.com/v1.0/me/photo/$value")
	if err == nil && photoResponse.StatusCode == 200 {
		// If photo exists, you would typically upload it to your storage and get a URL
		// For now, we'll leave it empty
		photoResponse.Body.Close()
	}

	result, err := oc.oauthService.ProcessOAuthLogin("microsoft", providerID, email, name, avatarURL)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}
