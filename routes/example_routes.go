package routes

import (
	"net/http"

	"github.com/not-empty/grit-bff/bootstrap"
	"github.com/not-empty/grit-bff/cache"
	"github.com/not-empty/grit-bff/middleware"
)

func setExampleRoutes(
	router *http.ServeMux,
	cacheClient cache.CacheClient,
) {
	exampleController := bootstrap.GetExampleControllerInstance(cacheClient)
	router.Handle("POST /web/v1/example/register", middleware.ClosedChain(exampleController.Register))
	router.Handle("GET /web/v1/example/list", middleware.ClosedChain(exampleController.List))
	router.Handle("GET /web/v1/example/{id}", middleware.ClosedChain(exampleController.Get))
}
