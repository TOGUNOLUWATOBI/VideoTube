package controllers

import (
	"log"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"

	"upload/models"
	"upload/services"

	"github.com/gin-gonic/gin"
)

type UploadController struct {
	uploadService services.UploadService
}

func NewUploadController(uploadService services.UploadService) *UploadController {
	return &UploadController{
		uploadService: uploadService,
	}
}

type UploadVideoRequest struct {
	Title       string `form:"title" binding:"required"`
	Description string `form:"description"`
	IsPublic    *bool  `form:"is_public"` // Pointer to allow optional field
}

// @Summary Upload Video
// @Description Upload a video file for processing and transcoding. Supports MP4, AVI, MOV, MKV formats. Max size: 500MB. The video will be transcoded into multiple qualities (1080p, 720p, 480p, 360p) for adaptive streaming.
// @Tags Upload
// @Accept multipart/form-data
// @Produce json
// @Security BearerAuth
// @Param file formData file true "Video file (MP4, AVI, MOV, MKV)"
// @Param title formData string true "Video title" example("My Awesome Video")
// @Param description formData string false "Video description" example("This is a sample video description")
// @Param is_public formData boolean false "Whether the video is public (default: true)" example(true)
// @Success 201 {object} models.Video "Video uploaded successfully and transcoding started"
// @Failure 400 {object} ErrorResponse "Invalid file, format not supported, or file too large"
// @Failure 401 {object} ErrorResponse "Unauthorized - invalid or missing JWT token"
// @Failure 413 {object} ErrorResponse "File size exceeds maximum allowed (500MB)"
// @Failure 500 {object} ErrorResponse "Internal server error during upload or transcoding"
// @Router /api/v1/upload/video [post]
func (uc *UploadController) UploadVideo(c *gin.Context) {
	// Get user ID from middleware
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User ID not found"})
		return
	}

	userIDStr, ok := userID.(string)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid user ID"})
		return
	}

	// Parse form data
	var req UploadVideoRequest
	if err := c.ShouldBind(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Debug logging
	log.Printf("DEBUG: Received upload request - Title: %s, IsPublic from struct: %v", req.Title, req.IsPublic)
	log.Printf("DEBUG: PostForm is_public value: '%s'", c.PostForm("is_public"))

	// Parse is_public from form - handle it explicitly
	isPublic := true // Default to public
	if isPublicStr := c.PostForm("is_public"); isPublicStr != "" {
		log.Printf("DEBUG: Parsing is_public string: '%s'", isPublicStr)
		// Convert string to boolean
		if isPublicStr == "false" || isPublicStr == "0" {
			isPublic = false
			log.Printf("DEBUG: Set isPublic to false")
		} else if isPublicStr == "true" || isPublicStr == "1" {
			isPublic = true
			log.Printf("DEBUG: Set isPublic to true")
		}
	} else if req.IsPublic != nil {
		// Fallback to the struct field if form parsing worked
		isPublic = *req.IsPublic
		log.Printf("DEBUG: Using struct value, isPublic: %v", isPublic)
	}

	log.Printf("DEBUG: Final isPublic value: %v", isPublic)

	// Get uploaded file
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No file uploaded or invalid file"})
		return
	}

	// Validate file extension
	ext := filepath.Ext(file.Filename)
	if ext == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "File must have an extension"})
		return
	}

	// Upload and process video
	video, err := uc.uploadService.UploadVideo(c.Request.Context(), userIDStr, file, req.Title, req.Description, isPublic)
	if err != nil {
		// Check if it's a validation error or server error
		if contains(err.Error(), "validation failed") || contains(err.Error(), "file size") || contains(err.Error(), "format") {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to upload video"})
		}
		return
	}

	c.JSON(http.StatusCreated, video)
}

// @Summary Get Video
// @Description Get video details by ID including transcoding status and available quality options. Returns pre-signed thumbnail URL valid for 7 days.
// @Tags Upload
// @Produce json
// @Security BearerAuth
// @Param id path string true "Video ID (UUID format)"
// @Success 200 {object} models.Video "Video details retrieved successfully"
// @Failure 400 {object} ErrorResponse "Invalid video ID format"
// @Failure 401 {object} ErrorResponse "Unauthorized - invalid or missing JWT token"
// @Failure 404 {object} ErrorResponse "Video not found"
// @Failure 500 {object} ErrorResponse "Internal server error"
// @Router /api/v1/upload/video/{id} [get]
func (uc *UploadController) GetVideo(c *gin.Context) {
	videoID := c.Param("id")
	if videoID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Video ID is required"})
		return
	}

	video, err := uc.uploadService.GetVideo(c.Request.Context(), videoID)
	if err != nil {
		if contains(err.Error(), "not found") {
			c.JSON(http.StatusNotFound, gin.H{"error": "Video not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get video"})
		}
		return
	}

	// Generate pre-signed thumbnail URL (7-day expiration)
	if err := uc.uploadService.GenerateThumbnailURL(c.Request.Context(), video); err != nil {
		// Log error but don't fail the request
		log.Printf("Warning: failed to generate thumbnail URL: %v", err)
	}

	c.JSON(http.StatusOK, video)
}

// @Summary Get User Videos
// @Description Get paginated list of all videos uploaded by the authenticated user, ordered by creation date (newest first). Includes transcoding status and thumbnail URLs.
// @Tags Upload
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number (min: 1)" default(1) minimum(1)
// @Param limit query int false "Items per page (min: 1, max: 100)" default(10) minimum(1) maximum(100)
// @Success 200 {object} VideoListResponse "List of user videos with pagination info"
// @Failure 400 {object} ErrorResponse "Invalid pagination parameters"
// @Failure 401 {object} ErrorResponse "Unauthorized - invalid or missing JWT token"
// @Failure 500 {object} ErrorResponse "Internal server error"
// @Router /api/v1/upload/videos [get]
func (uc *UploadController) GetUserVideos(c *gin.Context) {
	// Get user ID from middleware
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User ID not found"})
		return
	}

	userIDStr, ok := userID.(string)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid user ID"})
		return
	}

	// Parse pagination parameters
	page := 1
	limit := 10

	if pageStr := c.Query("page"); pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		}
	}

	if limitStr := c.Query("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 100 {
			limit = l
		}
	}

	// Use GetAllVideos instead of GetUserVideos to get user's videos + all public videos
	videos, err := uc.uploadService.GetAllVideos(c.Request.Context(), userIDStr)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get videos"})
		return
	}

	// Simple pagination (in a real app, you'd do this in the database)
	total := len(videos)
	start := (page - 1) * limit
	end := start + limit

	if start >= total {
		videos = []*models.Video{}
	} else {
		if end > total {
			end = total
		}
		videos = videos[start:end]
	}

	// Generate pre-signed thumbnail URLs for all videos (7-day expiration)
	if err := uc.uploadService.GenerateThumbnailURLs(c.Request.Context(), videos); err != nil {
		log.Printf("Warning: failed to generate thumbnail URLs: %v", err)
	}

	response := gin.H{
		"videos": videos,
		"pagination": gin.H{
			"page":       page,
			"limit":      limit,
			"total":      total,
			"totalPages": (total + limit - 1) / limit,
		},
	}

	c.JSON(http.StatusOK, response)
}

// @Summary Delete Video
// @Description Delete a video and all associated files
// @Tags Upload
// @Produce json
// @Security BearerAuth
// @Param id path string true "Video ID"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /api/v1/upload/video/{id} [delete]
func (uc *UploadController) DeleteVideo(c *gin.Context) {
	// Get user ID from middleware
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User ID not found"})
		return
	}

	userIDStr, ok := userID.(string)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid user ID"})
		return
	}

	videoID := c.Param("id")
	if videoID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Video ID is required"})
		return
	}

	err := uc.uploadService.DeleteVideo(c.Request.Context(), videoID, userIDStr)
	if err != nil {
		if contains(err.Error(), "not found") {
			c.JSON(http.StatusNotFound, gin.H{"error": "Video not found"})
		} else if contains(err.Error(), "unauthorized") {
			c.JSON(http.StatusForbidden, gin.H{"error": "You don't have permission to delete this video"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete video"})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Video deleted successfully"})
}

// @Summary Health Check
// @Description Check if the upload service is running
// @Tags Health
// @Produce json
// @Success 200 {object} map[string]string
// @Router /api/v1/upload/healthz [get]
func (uc *UploadController) HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "ok",
		"service": "upload-service",
	})
}

// @Summary Get Public Videos
// @Description Get all public videos (no authentication required). Returns paginated list of videos with thumbnails.
// @Tags Upload
// @Produce json
// @Param page query int false "Page number (min: 1)" default(1) minimum(1)
// @Param limit query int false "Items per page (min: 1, max: 100)" default(10) minimum(1) maximum(100)
// @Success 200 {object} VideoListResponse "List of public videos with pagination info"
// @Failure 500 {object} ErrorResponse "Internal server error"
// @Router /api/v1/upload/public-videos [get]
func (uc *UploadController) GetPublicVideos(c *gin.Context) {
	// Parse pagination parameters
	page := 1
	limit := 10

	if pageStr := c.Query("page"); pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		}
	}

	if limitStr := c.Query("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 100 {
			limit = l
		}
	}

	videos, err := uc.uploadService.GetPublicVideos(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get videos"})
		return
	}

	// Simple pagination
	total := len(videos)
	start := (page - 1) * limit
	end := start + limit

	if start >= total {
		videos = []*models.Video{}
	} else {
		if end > total {
			end = total
		}
		videos = videos[start:end]
	}

	// Generate pre-signed thumbnail URLs for all videos (7-day expiration)
	if err := uc.uploadService.GenerateThumbnailURLs(c.Request.Context(), videos); err != nil {
		log.Printf("Warning: failed to generate thumbnail URLs: %v", err)
	}

	response := gin.H{
		"videos": videos,
		"pagination": gin.H{
			"page":       page,
			"limit":      limit,
			"total":      total,
			"totalPages": (total + limit - 1) / limit,
		},
	}

	c.JSON(http.StatusOK, response)
}

// @Summary Get Video Stream URLs
// @Description Get fresh pre-signed URLs (valid for 24 hours) for streaming all available quality versions of a video. Returns URLs for 1080p, 720p, 480p, 360p, and thumbnail. For private videos, requires authentication as the video owner.
// @Tags Upload
// @Produce json
// @Param id path string true "Video ID (UUID format)"
// @Success 200 {object} StreamURLsResponse "Stream URLs generated successfully"
// @Failure 400 {object} ErrorResponse "Invalid video ID or video not ready for streaming"
// @Failure 403 {object} ErrorResponse "Access denied - private video or not the owner"
// @Failure 404 {object} ErrorResponse "Video not found"
// @Failure 500 {object} ErrorResponse "Failed to generate stream URLs"
// @Router /api/v1/upload/video/{id}/stream-urls [get]
func (uc *UploadController) GetVideoStreamURLs(c *gin.Context) {
	videoID := c.Param("id")
	if videoID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Video ID is required"})
		return
	}

	// Try to get user ID from middleware (optional)
	userID, _ := c.Get("user_id")
	userIDStr := ""
	if userID != nil {
		if uid, ok := userID.(string); ok {
			userIDStr = uid
		}
	}

	// Get video with transcode job
	video, err := uc.uploadService.GetVideo(c.Request.Context(), videoID)
	if err != nil {
		if contains(err.Error(), "not found") {
			c.JSON(http.StatusNotFound, gin.H{"error": "Video not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get video"})
		}
		return
	}

	// For private videos, check if the requester is the owner
	if !video.IsPublic && video.UserID != userIDStr {
		c.JSON(http.StatusForbidden, gin.H{"error": "Access denied - private video or not the owner"})
		return
	}

	// Check if video is ready for streaming
	if video.Status != models.VideoStatusReady {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":  "Video is not ready for streaming",
			"status": video.Status,
		})
		return
	}

	// Get stream URLs for all qualities
	streamURLs, err := uc.uploadService.GetVideoStreamURLs(c.Request.Context(), videoID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate stream URLs"})
		return
	}

	response := map[string]interface{}{
		"video_id":   videoID,
		"title":      video.Title,
		"status":     video.Status,
		"is_public":  video.IsPublic,
		"urls":       streamURLs,
		"expires_in": "24 hours",
	}

	c.PureJSON(http.StatusOK, response)
}

func contains(s, substr string) bool {
	return strings.Contains(s, substr)
}
