package auth

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Claims defines the structure of the JWT claims.
type Claims struct {
	UserID string `json:"user_id"`
	Type   string `json:"type"` // "access" or "refresh"
	jwt.RegisteredClaims
}

// GenerateJWT creates a new JWT for a given user ID.
func GenerateJWT(userID, secret string, expirationTime time.Time) (string, error) {
	return GenerateJWTWithType(userID, secret, expirationTime, "access")
}

// GenerateJWTWithType creates a new JWT with a specific type
func GenerateJWTWithType(userID, secret string, expirationTime time.Time, tokenType string) (string, error) {
	claims := &Claims{
		UserID: userID,
		Type:   tokenType,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

// GenerateAccessToken creates a short-lived access token
func GenerateAccessToken(userID, secret string) (string, error) {
	expirationTime := time.Now().Add(15 * time.Minute) // 15 minutes
	return GenerateJWTWithType(userID, secret, expirationTime, "access")
}

// GenerateRefreshToken creates a long-lived refresh token
func GenerateRefreshTokenJWT(userID, secret string) (string, error) {
	expirationTime := time.Now().Add(30 * 24 * time.Hour) // 30 days
	return GenerateJWTWithType(userID, secret, expirationTime, "refresh")
}

// ValidateJWT validates a JWT token and returns the claims
func ValidateJWT(tokenString, secret string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(secret), nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims, nil
	}

	return nil, jwt.ErrInvalidKey
}
