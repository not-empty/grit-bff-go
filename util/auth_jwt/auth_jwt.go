package authjwt

import (
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type CustomClaims struct {
	IsRefreshToken bool `json:"is_refresh_token"`
	jwt.RegisteredClaims
}

func GenerateToken(userID string, expiresIn time.Duration, isRefreshToken bool) (string, error) {
	tokenSecret := os.Getenv("JWT_SECRET")

	if len(tokenSecret) == 0 {
		return "", fmt.Errorf("empty jwt secret")
	}

	hmacSampleSecret := []byte(tokenSecret)

	now := time.Now()
	claims := CustomClaims{
		IsRefreshToken: isRefreshToken,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID,
			ExpiresAt: jwt.NewNumericDate(now.Add(expiresIn)),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	return token.SignedString(hmacSampleSecret)
}

func ValidateToken(tokenStr string, isRefreshToken bool) (string, int64, error) {
	tokenSecret := os.Getenv("JWT_SECRET")
	if len(tokenSecret) == 0 {
		return "", 0, fmt.Errorf("empty jwt secret")
	}

	claims := &CustomClaims{}

	token, err := jwt.ParseWithClaims(tokenStr, claims, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("invalid signing method")
		}
		return []byte(tokenSecret), nil
	})

	if err != nil {
		return "", 0, err
	}

	if !token.Valid {
		return "", 0, errors.New("invalid token")
	}

	if claims.ExpiresAt != nil && claims.ExpiresAt.Before(time.Now()) {
		return "", 0, errors.New("token expired")
	}

	if claims.IsRefreshToken != isRefreshToken {
		return "", 0, errors.New("token type mismatch")
	}

	duration := time.Until(claims.ExpiresAt.Time)
	minutesLeft := int64(duration.Minutes())

	return claims.Subject, minutesLeft, nil // Aqui retorna o userID
}
