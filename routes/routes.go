package routes

import (
	"net/http"

	"github.com/not-empty/grit-bff/bootstrap"
	"github.com/not-empty/grit-bff/cache"
	"github.com/not-empty/grit-bff/domains/health"
)

func GetRoutes(cacheClient cache.CacheClient) *http.ServeMux {
	router := http.NewServeMux()

	healthController := health.NewController()
	router.HandleFunc("GET /health", healthController.Process)

	authController := bootstrap.GetAuthControllerInstance(cacheClient)
	router.HandleFunc("POST /web/v1/auth/login", authController.Login)
	router.HandleFunc("POST /web/v1/auth/refresh", authController.Refresh)

	setExampleRoutes(router, cacheClient)

	return router
}
