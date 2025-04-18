package user

import (
	"encoding/json"
	"net/http"

	baseapi "github.com/not-empty/grit-bff/base_api"
	"github.com/not-empty/grit-bff/config"
)

type UserServiceInterface interface {
	Get() ([]User, error)
	GetOne(string) (User, error)
}

type UserController struct {
	service UserServiceInterface
}

func NewUserController() *UserController {
	return &UserController{
		service: &UserService{
			api: &baseapi.BaseApi[User]{
				State:       config.GetMSRequestState(),
				ServiceName: "user",
				DomainName:  "user",
			},
		},
	}
}

func (c *UserController) RegisterRoutes(router *http.ServeMux) {
	router.HandleFunc("GET /user", c.listUsers)
	router.HandleFunc("GET /user/{id}", c.getUser)
}

func (c *UserController) listUsers(w http.ResponseWriter, r *http.Request) {
	userData, err := c.service.Get()
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Error to get Users"))
		return
	}

	encoded, err := json.Marshal(userData)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Error to encode data"))
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write(encoded)
}

func (c *UserController) getUser(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	userData, err := c.service.GetOne(id)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Error to get User"))
		return
	}

	encoded, err := json.Marshal(userData)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Error to encode data"))
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write(encoded)
}
