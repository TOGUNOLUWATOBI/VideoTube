package models

import (
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"time"
)

// TestUser model for SQLite tests (without PostgreSQL-specific features)
type TestUser struct {
	ID                  string     `gorm:"type:text;primary_key" json:"id"`
	Username            string     `gorm:"type:varchar(255);uniqueIndex;not null" json:"username"`
	Email               string     `gorm:"type:varchar(255);uniqueIndex;not null" json:"email"`
	PasswordHash        string     `gorm:"type:varchar(255)" json:"-"`
	AvatarURL           string     `gorm:"type:varchar(255)" json:"avatar_url"`
	Provider            string     `gorm:"type:varchar(50)" json:"provider"`
	ProviderID          string     `gorm:"type:varchar(255)" json:"provider_id"`
	EmailVerified       bool       `gorm:"default:false" json:"email_verified"`
	EmailVerifyToken    string     `gorm:"type:varchar(255)" json:"-"`
	PasswordResetToken  string     `gorm:"type:varchar(255)" json:"-"`
	PasswordResetExpiry *time.Time `gorm:"type:datetime" json:"-"`
	RefreshToken        string     `gorm:"type:varchar(500)" json:"-"`
	RefreshTokenExpiry  *time.Time `gorm:"type:datetime" json:"-"`
	CreatedAt           time.Time  `json:"created_at"`
	UpdatedAt           time.Time  `json:"updated_at"`
}

func (u *TestUser) BeforeCreate(tx *gorm.DB) error {
	if u.ID == "" {
		u.ID = uuid.New().String()
	}
	return nil
}

// Convert TestUser methods to match User model
func (u *TestUser) SetPassword(password string) error {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	u.PasswordHash = string(hashedPassword)
	return nil
}

func (u *TestUser) CheckPassword(password string) bool {
	if u.PasswordHash == "" {
		return false
	}
	err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password))
	return err == nil
}

func (u *TestUser) GenerateEmailVerifyToken() {
	u.EmailVerifyToken = uuid.New().String()
}

func (u *TestUser) GeneratePasswordResetToken() {
	u.PasswordResetToken = uuid.New().String()
	expiry := time.Now().Add(1 * time.Hour)
	u.PasswordResetExpiry = &expiry
}

func (u *TestUser) GenerateRefreshToken() {
	u.RefreshToken = uuid.New().String()
	expiry := time.Now().Add(30 * 24 * time.Hour)
	u.RefreshTokenExpiry = &expiry
}

func (u *TestUser) IsPasswordResetValid() bool {
	return u.PasswordResetExpiry != nil && time.Now().Before(*u.PasswordResetExpiry)
}

func (u *TestUser) IsRefreshTokenValid() bool {
	return u.RefreshTokenExpiry != nil && time.Now().Before(*u.RefreshTokenExpiry)
}
