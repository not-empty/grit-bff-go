package routes

import (
	"net/http"

	"github.com/not-empty/grit-bff/api"
	"github.com/not-empty/grit-bff/cache"
	"github.com/not-empty/grit-bff/config"
	"github.com/not-empty/grit-bff/domains/user"
	"github.com/not-empty/grit-bff/middleware"
)

func GetRoutes(cacheClient cache.CacheClient) *http.ServeMux {
	router := http.NewServeMux()

	userService := &user.UserService{
		Api: api.NewBaseApi[user.User](
			config.GetMSRequestState(),
			"user",
			"user",
		),
		Cache: cacheClient,
	}

	userController := user.NewUserController(userService)

	router.Handle("POST /user/add", middleware.ClosedChain(userController.Register))
	router.HandleFunc("POST /auth/login", userController.Login)
	router.HandleFunc("POST /auth/refresh", userController.Refresh)

	return router
}
