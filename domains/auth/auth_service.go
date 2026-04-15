package auth

import (
	"context"
	"net/http"
	"time"

	"github.com/bradfitz/gomemcache/memcache"
	"github.com/not-empty/grit-bff/cache"
	customerror "github.com/not-empty/grit-bff/server/custom_error"

	authjwt "github.com/not-empty/grit-bff/util/auth_jwt"
	"github.com/not-empty/grit-bff/util/logger"
)

type ServiceInterface interface {
	Login(ctx context.Context) (token string, refreshToken string, err error)
	Refresh(ctx context.Context, refreshToken string) (newAccessToken string, err error)
}

type Service struct {
	Cache      cache.CacheClient
	JwtManager authjwt.JwtManager
}

func (s *Service) Login(ctx context.Context) (token string, refreshToken string, err error) {
	/*
	 * Bussiness rules from login
	 */
	token, err = s.JwtManager.GenerateToken("referenceID", 15*time.Minute, false)
	if err != nil {
		logger.Error("auth_service", "Login", "Error to generate auth token", err)
		return "", "", err
	}

	refreshToken, err = s.JwtManager.GenerateToken("referenceID", 12*time.Hour, true)

	if err != nil {
		logger.Error("auth_service", "Login", "Error to generate refresh token", err)
	}

	err = s.Cache.Set(ctx, &memcache.Item{
		Key:        refreshToken,
		Value:      []byte("referenceID"),
		Expiration: int32(43200), //12 hours
	})

	if err != nil {
		logger.Error("auth_service", "Login", "Error to set refresh token on memcache", err)
	}

	return token, refreshToken, err
}

func (s *Service) Refresh(ctx context.Context, refreshToken string) (newAccessToken string, err error) {
	referenceID, timeLeft, err := s.JwtManager.ValidateToken(refreshToken, true)
	if err != nil || timeLeft == 0 {
		return "", &customerror.CustomError{
			StatusCode: http.StatusUnauthorized,
			Message:    "invalid refresh token",
		}
	}

	_, err = s.Cache.Get(ctx, refreshToken)
	if err != nil {
		if err == memcache.ErrCacheMiss {
			return "", &customerror.CustomError{
				StatusCode: http.StatusUnauthorized,
				Message:    "invalid refresh token",
			}
		}

		logger.Error("auth_service", "Refresh", "Error to get refresh token from cache", err)
		return "", err
	}

	if referenceID == "" {
		return "", &customerror.CustomError{
			StatusCode: http.StatusUnauthorized,
			Message:    "invalid refresh token",
		}
	}

	newAccessToken, err = s.JwtManager.GenerateToken(referenceID, 15*time.Minute, false)
	if err != nil {
		logger.Error("auth_service", "Refresh", "Error to generate auth token", err)
		return "", err
	}

	return newAccessToken, nil
}
