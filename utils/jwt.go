package utils

import (
	"errors"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
	_ "github.com/joho/godotenv/autoload"
)

var JWTKey = mustLoadToken()

func mustLoadToken() []byte {
	k := os.Getenv("JWT_SECRET")

	if len(k) < 32 {
		panic("JWT_SECRET must be set (at least 32 chars)")
	}

	return []byte(k)
}

func generate(
	userID uint,
	tokenType string,
	ttl time.Duration,
) (string, error) {
	claims := jwt.MapClaims{
		"user_id": userID,
		"type":    tokenType,
		"iat":     time.Now().Unix(),
		"exp":     time.Now().Add(ttl).Unix(),
	}

	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(JWTKey)
}

func GenerateToken(userId uint) (string, error) {
	return generate(userId, "access", 15*time.Minute)
}

func GenerateRefreshToken(userId uint) (string, error) {
	return generate(userId, "refresh", 7*24*time.Hour)
}

func ParseToken(tokenString, exceptedType string) (uint, error) {
	token, err := jwt.Parse(tokenString, func(t *jwt.Token) (any, error) {
		return JWTKey, nil
	}, jwt.WithValidMethods([]string{"HS256"}))

	if err != nil || !token.Valid {
		return 0, errors.New("invalid token")
	}

	claims, ok := token.Claims.(jwt.MapClaims)

	if !ok {
		return 0, errors.New("invalid claims")
	}

	if t, _ := claims["type"].(string); t != exceptedType {
		return 0, errors.New("wrong token type")
	}

	id, ok := claims["user_id"].(float64)

	if !ok {
		return 0, errors.New("invalid user id")
	}

	return uint(id), nil
}
