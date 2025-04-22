package user

import (
	"fmt"

	"github.com/not-empty/grit-bff/api"
	passwordhash "github.com/not-empty/grit-bff/util/password_hash"
)

type UserServiceInterface interface {
	Add(user UserRegister) error
	Login(email string, password string) (token string, err error)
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

func (s *UserService) Login(email string, password string) (string, error) {
	filter := "?filter=email:eql:" + email
	user, err := s.Api.List(filter)

	if err != nil || len(user) == 0 {
		return "", err
	}

	validPassword := passwordhash.CheckPasswordHash(password, user[0].Password)
	if !validPassword {
		return "", fmt.Errorf("invalid password")
	}

	token := "aoaksdoaskjd02k09dk2dk09wskdaś09dka0skdas0sd"

	return token, nil
}
