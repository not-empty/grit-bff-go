package routes

import (
	"net/http"

	"github.com/not-empty/grit-bff/domains/user"
)

func GetRoutes() *http.ServeMux {
	router := http.NewServeMux()

	userController := user.NewUserController()
	userController.RegisterRoutes(router)

	return router
}
