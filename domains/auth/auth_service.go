package auth

import (
	"fmt"
	"time"

	"github.com/bradfitz/gomemcache/memcache"
	"github.com/not-empty/grit-bff/cache"

	authjwt "github.com/not-empty/grit-bff/util/auth_jwt"
)

type ServiceInterface interface {
	Login() (token string, refreshToken string, err error)
	Refresh(refreshToken string) (newAccessToken string, err error)
}

type Service struct {
	Cache      cache.CacheClient
	JwtManager authjwt.JwtManager
}

func (s *Service) Login() (token string, refreshToken string, err error) {
	/*
	 * Bussiness rules from login
	 */
	token, err = s.JwtManager.GenerateToken("referenceID", 15*time.Minute, false)
	if err != nil {
		return "", "", err
	}

	refreshToken, _ = s.JwtManager.GenerateToken("referenceID", 12*time.Hour, true)

	err = s.Cache.Set(&memcache.Item{
		Key:        refreshToken,
		Value:      []byte("referenceID"),
		Expiration: int32(43200), //12 hours
	})

	return token, refreshToken, err
}

func (s *Service) Refresh(refreshToken string) (newAccessToken string, err error) {
	referenceID, timeLeft, err := s.JwtManager.ValidateToken(refreshToken, true)
	if err != nil || timeLeft == 0 {
		return "", fmt.Errorf("invalid refresh token: %w", err)
	}

	_, err = s.Cache.Get(refreshToken)
	if err != nil {
		if err == memcache.ErrCacheMiss {
			return "", fmt.Errorf("refresh token not found or expired")
		}

		return "", fmt.Errorf("error accessing cache: %w", err)
	}

	if referenceID == "" {
		return "", fmt.Errorf("invalid token payload")
	}

	newAccessToken, err = s.JwtManager.GenerateToken(referenceID, 15*time.Minute, false)
	if err != nil {
		return "", fmt.Errorf("could not generate new access token: %w", err)
	}

	return newAccessToken, nil
}
