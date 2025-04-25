package user

import (
	"fmt"
	"time"

	"github.com/bradfitz/gomemcache/memcache"
	"github.com/not-empty/grit-bff/api"
	"github.com/not-empty/grit-bff/cache"
	authjwt "github.com/not-empty/grit-bff/util/auth_jwt"
	passwordhash "github.com/not-empty/grit-bff/util/password_hash"
)

type UserServiceInterface interface {
	Add(user UserRegister) error
	Login(email string, password string) (token string, refreshToken string, err error)
	Refresh(refreshToken string) (newAccessToken string, err error)
}

type UserService struct {
	Cache      cache.CacheClient
	Api        api.BaseApiInterface[User]
	JwtManager authjwt.JwtManager
}

func (s *UserService) Add(user UserRegister) (err error) {
	user.Password, err = passwordhash.HashPassword(user.Password)
	if err != nil {
		return err
	}

	_, err = s.Api.Create(user)

	return err
}

func (s *UserService) Login(email string, password string) (token string, refreshToken string, err error) {
	filter := "?filter=email:eql:" + email
	user, err := s.Api.List(filter)

	if err != nil || len(user) == 0 {
		return "", "", err
	}

	validPassword := passwordhash.CheckPasswordHash(password, user[0].Password)
	if !validPassword {
		return "", "", fmt.Errorf("invalid password")
	}

	token, err = s.JwtManager.GenerateToken(user[0].ID, 15*time.Minute, false)
	if err != nil {
		return "", "", err
	}

	refreshToken, _ = s.JwtManager.GenerateToken(user[0].ID, 12*time.Hour, true)

	err = s.Cache.Set(&memcache.Item{
		Key:        refreshToken,
		Value:      []byte(user[0].ID),
		Expiration: int32(43200), //12 hours
	})

	return token, refreshToken, err
}

func (s *UserService) Refresh(refreshToken string) (newAccessToken string, err error) {
	userID, timeLeft, err := s.JwtManager.ValidateToken(refreshToken, true)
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

	if userID == "" {
		return "", fmt.Errorf("invalid token payload")
	}

	newAccessToken, err = s.JwtManager.GenerateToken(userID, 15*time.Minute, false)
	if err != nil {
		return "", fmt.Errorf("could not generate new access token: %w", err)
	}

	return newAccessToken, nil
}
