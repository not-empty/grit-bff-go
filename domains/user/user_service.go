package user

import (
	"fmt"
	"time"

	"github.com/not-empty/grit-bff/api"
	authjwt "github.com/not-empty/grit-bff/util/auth_jwt"
	passwordhash "github.com/not-empty/grit-bff/util/password_hash"
)

type UserServiceInterface interface {
	Add(user UserRegister) error
	Login(email string, password string) (token string, refreshToken string, err error)
}

type UserService struct {
	Api api.BaseApiInterface[User]
}

func (s *UserService) Add(user UserRegister) (err error) {
	user.Password, err = passwordhash.HashPassword(user.Password)
	if err != nil {
		return err
	}

	s.Api.Create(user)

	return nil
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

	token, err = authjwt.GenerateToken(user[0].ID, 15*time.Minute)
	if err != nil {
		return "", "", err
	}

	refreshToken, err = authjwt.GenerateToken(user[0].ID, 12*time.Hour)
	if err != nil {
		return "", "", err
	}

	return token, refreshToken, nil
}
