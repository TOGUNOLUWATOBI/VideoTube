package services

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"auth/auth"
	"auth/models"
	"auth/repositories"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type OAuthService interface {
	ProcessOAuthLogin(provider, providerID, email, name, avatarURL string) (*LoginResult, error)
}

type oauthService struct {
	userRepo  repositories.UserRepository
	jwtSecret string
}

func NewOAuthService(userRepo repositories.UserRepository, jwtSecret string) OAuthService {
	return &oauthService{
		userRepo:  userRepo,
		jwtSecret: jwtSecret,
	}
}

func (s *oauthService) ProcessOAuthLogin(provider, providerID, email, name, avatarURL string) (*LoginResult, error) {
	// First, try to find user by provider and provider ID
	user, err := s.userRepo.GetByProviderAndProviderID(provider, providerID)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	// If user not found by provider, try to find by email for account linking
	if user == nil {
		existingUser, err := s.userRepo.GetByEmail(email)
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, err
		}

		if existingUser != nil {
			// Link the OAuth account to existing user
			existingUser.Provider = provider
			existingUser.ProviderID = providerID
			if existingUser.AvatarURL == "" && avatarURL != "" {
				existingUser.AvatarURL = avatarURL
			}
			// Auto-verify email for OAuth users
			existingUser.EmailVerified = true
			existingUser.EmailVerifyToken = ""

			if err := s.userRepo.Update(existingUser); err != nil {
				return nil, err
			}
			user = existingUser
		} else {
			// Create new user with unique username
			// Generate username from email (before @) or use a unique identifier
			username := name
			if username == "" {
				// If no name provided, use email prefix
				emailParts := strings.Split(email, "@")
				if len(emailParts) > 0 {
					username = emailParts[0]
				} else {
					username = "user"
				}
			}

			// Ensure username is unique by appending provider ID suffix
			// This prevents duplicate username conflicts
			uniqueUsername := fmt.Sprintf("%s_%s", username, providerID[:8])

			user = &models.User{
				ID:            uuid.New().String(),
				Username:      uniqueUsername,
				Email:         email,
				AvatarURL:     avatarURL,
				Provider:      provider,
				ProviderID:    providerID,
				EmailVerified: true, // OAuth users are automatically verified
				CreatedAt:     time.Now(),
				UpdatedAt:     time.Now(),
			}

			if err := s.userRepo.Create(user); err != nil {
				return nil, err
			}
		}
	}

	// Generate tokens
	accessToken, err := auth.GenerateAccessToken(user.ID, s.jwtSecret)
	if err != nil {
		return nil, err
	}

	refreshToken, err := auth.GenerateRefreshTokenJWT(user.ID, s.jwtSecret)
	if err != nil {
		return nil, err
	}

	if err := s.userRepo.Update(user); err != nil {
		return nil, err
	}

	// Calculate expiration time
	claims, err := auth.ValidateJWT(accessToken, s.jwtSecret)
	if err != nil {
		return nil, err
	}

	return &LoginResult{
		User:         user,
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresAt:    claims.ExpiresAt.Unix(),
	}, nil
}
