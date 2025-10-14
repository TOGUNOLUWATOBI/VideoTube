package services

import (
	"fmt"
	"time"
	"errors"
	"auth/auth"
	"auth/models"
	"auth/repositories"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type AuthService interface {
	SignUp(username, email, password string) (*models.User, error)
	Login(email, password string) (*LoginResult, error)
	VerifyEmail(token string) error
	ForgotPassword(email string) error
	ResetPassword(token, newPassword string) error
	RefreshToken(userID string) (*TokenResult, error)
	GetProfile(userID string) (*models.User, error)
	UpdateProfile(userID, username, avatarURL string) (*models.User, error)
	ResendVerification(userID string) error
}

type LoginResult struct {
	User         *models.User `json:"user"`
	AccessToken  string       `json:"access_token"`
	RefreshToken string       `json:"refresh_token"`
	ExpiresAt    int64        `json:"expires_at"`
}

type TokenResult struct {
	AccessToken string `json:"access_token"`
	ExpiresAt   int64  `json:"expires_at"`
}

type authService struct {
	userRepo     repositories.UserRepository
	emailService *EmailService
	jwtSecret    string
}

func NewAuthService(userRepo repositories.UserRepository, emailService *EmailService, jwtSecret string) AuthService {
	return &authService{
		userRepo:     userRepo,
		emailService: emailService,
		jwtSecret:    jwtSecret,
	}
}

func (s *authService) SignUp(username, email, password string) (*models.User, error) {
	// Check if user already exists
	existingUser, err := s.userRepo.GetByEmail(email)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	if existingUser != nil {
		return nil, errors.New("user already exists")
	}

	// Create user
	user := &models.User{
		ID:           uuid.New().String(),
		Username:     username,
		Email:        email,
		EmailVerified: false,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	// Set password
	if err := user.SetPassword(password); err != nil {
		return nil, err
	}

	// Generate email verification token
	user.GenerateEmailVerifyToken()

	if err := s.userRepo.Create(user); err != nil {
		return nil, err
	}

	// Send verification email
	if err := s.emailService.SendEmailVerification(email, user.EmailVerifyToken, username); err != nil {
		// Log error but don't fail the signup
		fmt.Printf("Failed to send verification email: %v\n", err)
	}

	return user, nil
}

func (s *authService) Login(email, password string) (*LoginResult, error) {
	// Get user by email
	user, err := s.userRepo.GetByEmail(email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("user not found")
		}
		return nil, err
	}

	// Check password for non-OAuth users
	if user.Provider == "" {
		if !user.CheckPassword(password) {
			return nil, errors.New("invalid credentials")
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

	// Hash and store refresh token
	hashedRefreshToken, err := bcrypt.GenerateFromPassword([]byte(refreshToken), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user.RefreshToken = string(hashedRefreshToken)
	user.UpdatedAt = time.Now()
	if err := s.userRepo.Update(user); err != nil {
		return nil, err
	}

	// Get expiration time from token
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

func (s *authService) VerifyEmail(token string) error {
	user, err := s.userRepo.GetByEmailVerifyToken(token)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("invalid or expired token")
		}
		return err
	}

	// Update user
	user.EmailVerified = true
	user.EmailVerifyToken = ""
	user.UpdatedAt = time.Now()

	return s.userRepo.Update(user)
}

func (s *authService) ForgotPassword(email string) error {
	user, err := s.userRepo.GetByEmail(email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// Don't reveal if user exists or not
			return nil
		}
		return err
	}

	// Generate reset token
	user.GeneratePasswordResetToken()
	user.UpdatedAt = time.Now()

	if err := s.userRepo.Update(user); err != nil {
		return err
	}

	// Send reset email
	return s.emailService.SendPasswordReset(email, user.PasswordResetToken, user.Username)
}

func (s *authService) ResetPassword(token, newPassword string) error {
	user, err := s.userRepo.GetByPasswordResetToken(token)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("invalid or expired token")
		}
		return err
	}

	// Check if token is valid
	if !user.IsPasswordResetValid() {
		return errors.New("invalid or expired token")
	}

	// Set new password
	if err := user.SetPassword(newPassword); err != nil {
		return err
	}

	// Clear reset token and refresh tokens
	user.PasswordResetToken = ""
	user.PasswordResetExpiry = nil
	user.RefreshToken = "" // Invalidate all refresh tokens
	user.UpdatedAt = time.Now()

	return s.userRepo.Update(user)
}

func (s *authService) RefreshToken(userID string) (*TokenResult, error) {
	// Generate new access token
	accessToken, err := auth.GenerateAccessToken(userID, s.jwtSecret)
	if err != nil {
		return nil, err
	}

	// Get expiration time from token
	claims, err := auth.ValidateJWT(accessToken, s.jwtSecret)
	if err != nil {
		return nil, err
	}

	return &TokenResult{
		AccessToken: accessToken,
		ExpiresAt:   claims.ExpiresAt.Unix(),
	}, nil
}

func (s *authService) GetProfile(userID string) (*models.User, error) {
	user, err := s.userRepo.GetByID(userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("user not found")
		}
		return nil, err
	}
	return user, nil
}

func (s *authService) UpdateProfile(userID, username, avatarURL string) (*models.User, error) {
	user, err := s.userRepo.GetByID(userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("user not found")
		}
		return nil, err
	}

	// Update fields if provided
	if username != "" {
		user.Username = username
	}
	if avatarURL != "" {
		user.AvatarURL = avatarURL
	}
	user.UpdatedAt = time.Now()

	if err := s.userRepo.Update(user); err != nil {
		return nil, err
	}

	return user, nil
}

func (s *authService) ResendVerification(userID string) error {
	user, err := s.userRepo.GetByID(userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("user not found")
		}
		return err
	}

	if user.EmailVerified {
		return errors.New("email already verified")
	}

	// Generate new verification token
	user.GenerateEmailVerifyToken()
	user.UpdatedAt = time.Now()

	if err := s.userRepo.Update(user); err != nil {
		return err
	}

	// Send verification email
	return s.emailService.SendEmailVerification(user.Email, user.EmailVerifyToken, user.Username)
}
