package routes

import (
	"net/http"

	"github.com/not-empty/grit-bff/api"
	"github.com/not-empty/grit-bff/config"
	"github.com/not-empty/grit-bff/domains/user"
)

func GetRoutes() *http.ServeMux {
	router := http.NewServeMux()

	userService := &user.UserService{
		Api: api.NewBaseApi[user.User](
			config.GetMSRequestState(),
			"user",
			"user",
		),
	}

	userController := user.NewUserController(userService)

	router.HandleFunc("POST /user/add", userController.Register)
	router.HandleFunc("POST /user/login", userController.Login)

	return router
}
