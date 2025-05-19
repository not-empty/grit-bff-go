package routes

import (
	"net/http"

	"github.com/not-empty/grit-bff/bootstrap"
	"github.com/not-empty/grit-bff/cache"
	"github.com/not-empty/grit-bff/domains/health"
	"github.com/not-empty/grit-bff/middleware"
)

func GetRoutes(cacheClient cache.CacheClient) *http.ServeMux {
	router := http.NewServeMux()

	healthController := health.NewController()
	router.HandleFunc("GET /health", healthController.Process)

	authController := bootstrap.GetAuthControllerInstance(cacheClient)
	router.HandleFunc("POST /web/v1/auth/login", authController.Login)
	router.HandleFunc("POST /web/v1/auth/refresh", authController.Refresh)

	setWebRoutes(router, cacheClient)

	return router
}

func setWebRoutes(
	router *http.ServeMux,
	cacheClient cache.CacheClient,
) {
	exampleController := bootstrap.GetExampleControllerInstance(cacheClient)
	router.Handle("POST /web/v1/example/register", middleware.ClosedChain(exampleController.Register))
	router.Handle("GET /web/v1/example/list", middleware.ClosedChain(exampleController.List))
}
