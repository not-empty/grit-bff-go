package user

import (
	"fmt"

	"github.com/not-empty/grit-bff/api"
	passwordhash "github.com/not-empty/grit-bff/util/password_hash"
)

type UserServiceInterface interface {
	Get() ([]User, error)
	GetOne(string) (User, error)
	Add(user UserRegister) error
	Login(email string, password string) (token string, err error)
}

type UserService struct {
	api      api.BaseApiInterface[User]
	loginApi api.LoginApiInterface[User]
}

func (s *UserService) Add(user UserRegister) (err error) {
	user.Password, err = passwordhash.HashPassword(user.Password)
	if err != nil {
		return err
	}

	s.api.Create(user)

	return nil
}

func (s *UserService) Login(email string, password string) (string, error) {
	user, err := s.loginApi.Login(email)

	if err != nil {
		return "", err
	}

	validPassword := passwordhash.CheckPasswordHash(password, user.Password)

	if !validPassword {
		return "", fmt.Errorf("invalid password")
	}

	//gerar jwt
	token := "aoaksdoaskjd02k09dk2dk09wskdaś09dka0skdas0sd"

	return token, nil
}

func (s *UserService) Get() ([]User, error) {
	return s.api.List()
}

func (s *UserService) GetOne(id string) (User, error) {
	return s.api.GetOne(id)
}
