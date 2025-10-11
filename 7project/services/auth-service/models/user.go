package models

import (
	"time"

	"golang.org/x/crypto/bcrypt"
	"github.com/google/uuid"
    "gorm.io/gorm"
)

// User model based on the design document's ER diagram.
type User struct {
	ID           string    `gorm:"type:uuid;primary_key;json:"id"`
	Username     string    `gorm:"type:varchar(255);uniqueIndex;not null" json:"username"`
	Email        string    `gorm:"type:varchar(255);uniqueIndex;not null" json:"email"`
	PasswordHash string    `gorm:"type:varchar(255)" json:"-"` // Do not expose hash
	AvatarURL    string    `gorm:"type:varchar(255)" json:"avatar_url"`
	Provider     string    `gorm:"type:varchar(50)" json:"provider"`
	ProviderID   string    `gorm:"type:varchar(255)" json:"provider_id"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// SetPassword hashes the user's password and sets it on the model.
func (u *User) SetPassword(password string) error {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	u.PasswordHash = string(hashedPassword)
	return nil
}

// BeforeCreate will set a UUID rather than relying on the database.
func (user *User) BeforeCreate(tx *gorm.DB) (err error) {
    user.ID = uuid.New().String()
    return
}

// CheckPassword compares a plaintext password with the stored hash.
func (u *User) CheckPassword(password string) bool {
	if u.PasswordHash == "" {
		return false
	}
	err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password))
	return err == nil
}