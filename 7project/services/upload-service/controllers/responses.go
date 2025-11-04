package controllers

import "upload/models"

// Response models for Swagger documentation

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error string `json:"error" example:"Invalid request parameters"`
}

// MessageResponse represents a simple message response
type MessageResponse struct {
	Message string `json:"message" example:"Operation completed successfully"`
}

// HealthResponse represents the health check response
type HealthResponse struct {
	Status  string `json:"status" example:"healthy"`
	Service string `json:"service" example:"upload-service"`
	Version string `json:"version" example:"1.0.0"`
}

// PaginationInfo contains pagination metadata
type PaginationInfo struct {
	Page       int `json:"page" example:"1"`
	Limit      int `json:"limit" example:"10"`
	Total      int `json:"total" example:"42"`
	TotalPages int `json:"total_pages" example:"5"`
}

// VideoListResponse for listing videos with pagination
type VideoListResponse struct {
	Videos     []models.Video `json:"videos"`
	Pagination PaginationInfo `json:"pagination"`
}

// StreamURLsResponse contains signed URLs for all video qualities
type StreamURLsResponse struct {
	VideoID   string                `json:"video_id" example:"550e8400-e29b-41d4-a716-446655440000"`
	Title     string                `json:"title" example:"My Awesome Video"`
	Status    string                `json:"status" example:"ready"`
	IsPublic  bool                  `json:"is_public" example:"true"`
	URLs      models.TranscodedURLs `json:"urls"`
	ExpiresIn string                `json:"expires_in" example:"24 hours"`
}

// DeleteVideoResponse confirms video deletion
type DeleteVideoResponse struct {
	Message string `json:"message" example:"Video deleted successfully"`
}
