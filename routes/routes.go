package routes

import (
	"net/http"

	"github.com/not-empty/grit-bff/bootstrap"
	"github.com/not-empty/grit-bff/cache"
	"github.com/not-empty/grit-bff/middleware"
)

func GetRoutes(cacheClient cache.CacheClient) *http.ServeMux {
	router := http.NewServeMux()

	setWebRoutes(router, cacheClient)
	setMobileRoutes(router, cacheClient)

	return router
}

func setWebRoutes(
	router *http.ServeMux,
	cacheClient cache.CacheClient,
) {
	userController := bootstrap.GetUserControllerInstance(cacheClient)

	router.Handle("POST /web/v1/user/register", middleware.ClosedChain(userController.Register))
	router.HandleFunc("POST /web/v1/auth/login", userController.Login)
	router.HandleFunc("POST /web/v1/auth/refresh", userController.Refresh)
}

func setMobileRoutes(
	router *http.ServeMux,
	cacheClient cache.CacheClient,
) {
	userController := bootstrap.GetUserControllerInstance(cacheClient)

	router.HandleFunc("POST /mobile/v1/auth/login", userController.MobileLogin)
	router.HandleFunc("POST /mobile/v1/auth/refresh", userController.Refresh)
}
