package controllers

import "auth/models"

// Response models for Swagger documentation

// SignUpResponse represents the response after successful user registration
type SignUpResponse struct {
	Message string      `json:"message" example:"User created successfully. Please check your email for verification."`
	UserID  string      `json:"user_id" example:"550e8400-e29b-41d4-a716-446655440000"`
	User    UserSummary `json:"user"`
}

// UserSummary contains basic user information
type UserSummary struct {
	ID       string `json:"id" example:"550e8400-e29b-41d4-a716-446655440000"`
	Username string `json:"username" example:"johndoe"`
	Email    string `json:"email" example:"john@example.com"`
}

// MessageResponse represents a simple message response
type MessageResponse struct {
	Message string `json:"message" example:"Operation completed successfully"`
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error string `json:"error" example:"Invalid request parameters"`
}

// HealthResponse represents the health check response
type HealthResponse struct {
	Status  string `json:"status" example:"healthy"`
	Service string `json:"service" example:"auth-service"`
	Version string `json:"version" example:"1.0.0"`
}

// VideoListResponse for listing videos with pagination
type VideoListResponse struct {
	Videos     []models.User `json:"videos"`
	Total      int           `json:"total" example:"42"`
	Page       int           `json:"page" example:"1"`
	Limit      int           `json:"limit" example:"10"`
	TotalPages int           `json:"total_pages" example:"5"`
}
