package controllers

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"io/ioutil"
	"net/http"
	"strings"

	"upload/config"
	"upload/services"

	"github.com/gin-gonic/gin"
)

type WebhookController struct {
	webhookService services.WebhookService
	config         *config.Config
}

func NewWebhookController(webhookService services.WebhookService, cfg *config.Config) *WebhookController {
	return &WebhookController{
		webhookService: webhookService,
		config:         cfg,
	}
}

// @Summary Transcoding Webhook
// @Description Receive webhook notifications from Google Transcoder
// @Tags Webhook
// @Accept json
// @Produce json
// @Param X-Webhook-Signature header string true "Webhook signature"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /api/v1/upload/webhook/transcoding [post]
func (wc *WebhookController) HandleTranscodingWebhook(c *gin.Context) {
	// Read the request body
	body, err := ioutil.ReadAll(c.Request.Body)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to read request body"})
		return
	}

	// Verify webhook signature
	signature := c.GetHeader("X-Webhook-Signature")
	if !wc.verifyWebhookSignature(body, signature) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid webhook signature"})
		return
	}

	// Process the webhook
	if err := wc.webhookService.HandleTranscodingWebhook(c.Request.Context(), body); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to process webhook"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Webhook processed successfully"})
}

// verifyWebhookSignature verifies that the webhook came from Google
func (wc *WebhookController) verifyWebhookSignature(body []byte, signature string) bool {
	if signature == "" {
		return false
	}

	// Remove "sha256=" prefix if present
	signature = strings.TrimPrefix(signature, "sha256=")

	// Compute HMAC-SHA256
	mac := hmac.New(sha256.New, []byte(wc.config.WebhookSecret))
	mac.Write(body)
	expectedSignature := hex.EncodeToString(mac.Sum(nil))

	// Compare signatures
	return hmac.Equal([]byte(signature), []byte(expectedSignature))
}
