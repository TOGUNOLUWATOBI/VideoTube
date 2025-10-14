package unit

import (
	"testing"
	"auth/models"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func TestUserEmailVerification(t *testing.T) {
	db, _ := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	db.AutoMigrate(&models.TestUser{})
	
	user := models.TestUser{
		Username: "testuser",
		Email:    "test@example.com",
	}
	user.GenerateEmailVerifyToken()
	db.Create(&user)
	
	if user.EmailVerifyToken == "" {
		t.Error("expected email verification token to be generated")
	}
	
	// Verify email
	user.EmailVerified = true
	user.EmailVerifyToken = ""
	db.Save(&user)
	
	if !user.EmailVerified {
		t.Error("expected user to be verified")
	}
}

func TestUserPasswordReset(t *testing.T) {
	db, _ := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	db.AutoMigrate(&models.TestUser{})
	
	user := models.TestUser{
		Username: "testuser",
		Email:    "test@example.com",
	}
	user.SetPassword("oldpassword")
	user.GeneratePasswordResetToken()
	db.Create(&user)
	
	if user.PasswordResetToken == "" {
		t.Error("expected password reset token to be generated")
	}
	
	if !user.IsPasswordResetValid() {
		t.Error("expected password reset token to be valid")
	}
	
	// Reset password
	user.SetPassword("newpassword")
	user.PasswordResetToken = ""
	user.PasswordResetExpiry = nil
	db.Save(&user)
	
	if !user.CheckPassword("newpassword") {
		t.Error("expected new password to work")
	}
}

func TestUserRefreshToken(t *testing.T) {
	user := models.TestUser{
		Username: "testuser",
		Email:    "test@example.com",
	}
	
	user.GenerateRefreshToken()
	
	if user.RefreshToken == "" {
		t.Error("expected refresh token to be generated")
	}
	
	if !user.IsRefreshTokenValid() {
		t.Error("expected refresh token to be valid")
	}
}
