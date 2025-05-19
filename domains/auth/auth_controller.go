package auth

import (
	"net/http"
	"time"

	requesttools "github.com/not-empty/grit-bff/util/request_tools"
)

type Controller struct {
	service ServiceInterface
}

func NewController(service ServiceInterface) *Controller {
	return &Controller{
		service: service,
	}
}

func (c *Controller) Login(w http.ResponseWriter, r *http.Request) {
	token, refreshToken, err := c.service.Login()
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

func (c *Controller) Refresh(w http.ResponseWriter, r *http.Request) {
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
