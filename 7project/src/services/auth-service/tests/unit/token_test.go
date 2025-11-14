package unit

import (
	"auth/auth"
	"testing"
	"time"
)

func TestGenerateJWT(t *testing.T) {
	token, err := auth.GenerateJWT("user-id-123", "mysecret", time.Now().Add(time.Hour))
	if err != nil {
		t.Fatalf("GenerateJWT failed: %v", err)
	}
	if token == "" {
		t.Error("Expected non-empty token string")
	}
}
