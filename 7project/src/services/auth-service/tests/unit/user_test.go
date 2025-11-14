package unit

import (
	"auth/models"
	"testing"
)

func TestSetPasswordAndCheckPassword(t *testing.T) {
	user := models.User{}
	password := "securepassword123"
	if err := user.SetPassword(password); err != nil {
		t.Fatalf("SetPassword failed: %v", err)
	}
	if !user.CheckPassword(password) {
		t.Error("CheckPassword should return true for correct password")
	}
	if user.CheckPassword("wrongpassword") {
		t.Error("CheckPassword should return false for incorrect password")
	}
}
