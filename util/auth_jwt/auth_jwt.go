package authjwt

import (
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func GenerateToken(userID string, expiresIn time.Duration) (string, error) {
	tokenSecret := os.Getenv("JWT_SECRET")

	if len(tokenSecret) == 0 {
		return "", fmt.Errorf("empty jwt secret")
	}

	hmacSampleSecret := []byte(tokenSecret)

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": userID,
		"nbf": time.Now().Unix(),                // valido a partir de agora
		"iat": time.Now().Unix(),                // emitido agora
		"exp": time.Now().Add(expiresIn).Unix(), // expira em 15 minutos
	})

	return token.SignedString(hmacSampleSecret)
}

func ValidateToken(tokenStr string) (string, int64, error) {
	tokenSecret := os.Getenv("JWT_SECRET")
	if len(tokenSecret) == 0 {
		return "", 0, fmt.Errorf("empty jwt secret")
	}

	token, err := jwt.ParseWithClaims(tokenStr, &jwt.RegisteredClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("invalid signing method")
		}
		return []byte(tokenSecret), nil
	})

	if err != nil {
		return "", 0, err
	}

	claims, ok := token.Claims.(*jwt.RegisteredClaims)
	if !ok || !token.Valid {
		return "", 0, errors.New("invalid token")
	}

	if claims.ExpiresAt != nil && claims.ExpiresAt.Before(time.Now()) {
		return "", 0, errors.New("token expired")
	}

	duration := time.Until(claims.ExpiresAt.Time)
	minutesLeft := int64(duration.Minutes())

	if minutesLeft < 0 {
		return "", 0, errors.New("token expired")
	}

	return claims.Subject, minutesLeft, nil // Aqui retorna o userID
}
