package routes

import (
	"net/http"

	"github.com/not-empty/grit-bff/bootstrap"
	"github.com/not-empty/grit-bff/cache"
	"github.com/not-empty/grit-bff/middleware"
)

func GetRoutes(cacheClient cache.CacheClient) *http.ServeMux {
	router := http.NewServeMux()

	userController := bootstrap.GetUserControllerInstance(cacheClient)

	router.Handle("POST /user/register", middleware.ClosedChain(userController.Register))
	router.HandleFunc("POST /auth/login", userController.Login)
	router.HandleFunc("POST /auth/refresh", userController.Refresh)

	return router
}
