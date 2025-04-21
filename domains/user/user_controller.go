package user

import (
	"net/http"
	"time"

	"github.com/not-empty/grit-bff/api"
	"github.com/not-empty/grit-bff/config"
	requesttools "github.com/not-empty/grit-bff/util/request_tools"
)

type UserController struct {
	service UserServiceInterface
}

func NewUserController() *UserController {
	return &UserController{
		service: &UserService{
			api: api.NewBaseApi[User](
				config.GetMSRequestState(),
				"user",
				"user",
			),
			loginApi: api.NewLoginApi[User](
				config.GetMSRequestState(),
				"user",
				"user",
			),
		},
	}
}

func (c *UserController) RegisterRoutes(router *http.ServeMux) {
	router.HandleFunc("GET /user", c.listUsers)
	router.HandleFunc("GET /user/{id}", c.getUser)
	router.HandleFunc("POST /user/add", c.register)
	router.HandleFunc("POST /user/login", c.login)
}

func (c *UserController) register(w http.ResponseWriter, r *http.Request) {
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

	c.service.Add(userRegister)
}

func (c *UserController) login(w http.ResponseWriter, r *http.Request) {
	var loginPayload struct {
		Email    string `json:"email"`
		Password string `json:"Password"`
	}

	loginData, err := requesttools.ValidateDate(r.Body, loginPayload)
	if err != nil {
		requesttools.ResponseHandler(w, http.StatusUnprocessableEntity, "InvalidData")
		return
	}

	token, err := c.service.Login(loginData.Email, loginData.Password)

	if err != nil {
		requesttools.ResponseHandler(w, http.StatusUnauthorized, "Invalid Credentials")
		return
	}

	cookie := &http.Cookie{
		Name:     "session_token",
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
		Expires:  time.Now().Add(24 * time.Hour),
	}

	http.SetCookie(w, cookie)

	requesttools.ResponseHandler(w, http.StatusOK, token)
}

func (c *UserController) listUsers(w http.ResponseWriter, r *http.Request) {
	userData, err := c.service.Get()
	if err != nil {
		requesttools.ResponseHandler(
			w,
			http.StatusInternalServerError,
			"Error to get Users",
		)
		return
	}

	requesttools.ResponseHandler(
		w,
		http.StatusOK,
		userData,
	)
}

func (c *UserController) getUser(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	userData, err := c.service.GetOne(id)
	if err != nil {
		requesttools.ResponseHandler(
			w,
			http.StatusInternalServerError,
			"Error to get User",
		)
		return
	}

	requesttools.ResponseHandler(
		w,
		http.StatusOK,
		userData,
	)
}
