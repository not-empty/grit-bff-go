package user

import (
	"net/http"
	"time"

	requesttools "github.com/not-empty/grit-bff/util/request_tools"
)

type UserController struct {
	service UserServiceInterface
}

func NewUserController(service UserServiceInterface) *UserController {
	return &UserController{
		service: service,
	}
}

func (c *UserController) Register(w http.ResponseWriter, r *http.Request) {
	var userRegister UserRegister
	var err error

	userRegister, err = requesttools.ValidateDate(r.Body, userRegister)
	if err != nil {
		requesttools.ResponseHandler(
			w,
			http.StatusUnprocessableEntity,
			"Invalid payload",
		)
		return
	}

	err = c.service.Add(userRegister)
	if err != nil {
		requesttools.ResponseHandler(w, http.StatusInternalServerError, "Internal error")
		return
	}

	requesttools.ResponseHandler(w, http.StatusNoContent, nil)
}

func (c *UserController) Login(w http.ResponseWriter, r *http.Request) {
	var loginPayload struct {
		Email    string `json:"email"`
		Password string `json:"Password"`
	}

	loginData, err := requesttools.ValidateDate(r.Body, loginPayload)
	if err != nil {
		requesttools.ResponseHandler(w, http.StatusUnprocessableEntity, "InvalidData")
		return
	}

	token, refreshToken, err := c.service.Login(loginData.Email, loginData.Password)
	if err != nil {
		requesttools.ResponseHandler(w, http.StatusUnauthorized, "Invalid Credentials")
		return
	}

	cookie := &http.Cookie{
		Name:     "X-refresh-token",
		Value:    refreshToken,
		Path:     "/",
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
		Expires:  time.Now().Add(24 * time.Hour),
	}

	http.SetCookie(w, cookie)

	tokenResponse := make(map[string]string)
	tokenResponse["token"] = token

	requesttools.ResponseHandler(w, http.StatusOK, tokenResponse)
}

func (c *UserController) Refresh(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("X-refresh-token")
	if err != nil || cookie.Value == "" {
		requesttools.ResponseHandler(w, http.StatusUnauthorized, "refresh token missing")
		return
	}

	newToken, err := c.service.Refresh(cookie.Value)
	if err != nil {
		requesttools.ResponseHandler(w, http.StatusUnauthorized, "Error to generate new token")
		return
	}

	tokenResponse := make(map[string]string)
	tokenResponse["token"] = newToken
	requesttools.ResponseHandler(w, http.StatusOK, tokenResponse)
}

func (c *UserController) MobileLogin(w http.ResponseWriter, r *http.Request) {
	var loginPayload struct {
		Email    string `json:"email"`
		Password string `json:"Password"`
	}

	loginData, err := requesttools.ValidateDate(r.Body, loginPayload)
	if err != nil {
		requesttools.ResponseHandler(w, http.StatusUnprocessableEntity, "InvalidData")
		return
	}

	token, refreshToken, err := c.service.Login(loginData.Email, loginData.Password)
	if err != nil {
		requesttools.ResponseHandler(w, http.StatusUnauthorized, "Invalid Credentials")
		return
	}

	tokenResponse := make(map[string]string)
	tokenResponse["token"] = token
	tokenResponse["refresh_token"] = refreshToken

	requesttools.ResponseHandler(w, http.StatusOK, tokenResponse)
}

func (c *UserController) MobileRefresh(w http.ResponseWriter, r *http.Request) {
	var tokendata struct {
		RefreshToken string `json:"refresh_token"`
	}

	tokenData, err := requesttools.ValidateDate(r.Body, tokendata)
	if err != nil || len(tokenData.RefreshToken) == 0 {
		requesttools.ResponseHandler(w, http.StatusUnprocessableEntity, "InvalidToken")
		return
	}

	newToken, err := c.service.Refresh(tokenData.RefreshToken)
	if err != nil {
		requesttools.ResponseHandler(w, http.StatusUnauthorized, "Error to generate new token")
	}

	tokenResponse := make(map[string]string)
	tokenResponse["token"] = newToken
	requesttools.ResponseHandler(w, http.StatusOK, tokenResponse)
}
