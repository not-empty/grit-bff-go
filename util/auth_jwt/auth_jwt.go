package authjwt

import (
	"errors"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var JwtInstance JwtManager

type JwtManager interface {
	GenerateToken(userID string, expiresIn time.Duration, isRefreshToken bool) (string, error)
	ValidateToken(token string, isRefreshToken bool) (string, int64, error)
}

type DefaultJwtManager struct {
	Secret string
}

func NewDefaultJwtManager() (JwtManager, error) {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		return nil, fmt.Errorf("JWT_SECRET is not set")
	}
	return &DefaultJwtManager{Secret: secret}, nil
}

func InitAuth() {
	jwtManager, err := NewDefaultJwtManager()
	if err != nil {
		log.Fatalln("Error initializing jwt manager:", err)
	}
	SetJwtManager(jwtManager)
}

func SetJwtManager(jwtInstance JwtManager) {
	JwtInstance = jwtInstance
}

func GetJwtManager() (JwtManager, error) {
	if JwtInstance == nil {
		return nil, fmt.Errorf("error JWT is not setted")
	}

	return JwtInstance, nil
}

type CustomClaims struct {
	IsRefreshToken bool `json:"is_refresh_token"`
	jwt.RegisteredClaims
}

func (j *DefaultJwtManager) GenerateToken(userID string, expiresIn time.Duration, isRefreshToken bool) (string, error) {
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
	return token.SignedString([]byte(j.Secret))
}

func (j *DefaultJwtManager) ValidateToken(tokenStr string, isRefreshToken bool) (string, int64, error) {
	claims := &CustomClaims{}

	token, err := jwt.ParseWithClaims(tokenStr, claims, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("invalid signing method")
		}
		return []byte(j.Secret), nil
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

	minutesLeft := int64(time.Until(claims.ExpiresAt.Time).Minutes())
	return claims.Subject, minutesLeft, nil
}
