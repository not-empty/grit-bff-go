package main

import (
	"context"
	"log"
	"os"

	"github.com/joho/godotenv"
	"github.com/not-empty/grit-bff/cache"
	"github.com/not-empty/grit-bff/config"
	"github.com/not-empty/grit-bff/middleware"
	"github.com/not-empty/grit-bff/routes"
	"github.com/not-empty/grit-bff/server"
	authjwt "github.com/not-empty/grit-bff/util/auth_jwt"
	"github.com/not-empty/grit-bff/util/metrics"
	"github.com/not-empty/grit-bff/util/network"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatalln("Error loading .env file", err.Error())
	}

	useOtel := os.Getenv("USE_OTEL") == "true"
	if useOtel {
		shutdown := metrics.InitObservability()
		defer shutdown(context.Background())
	}

	memcacheClient := cache.InitCache(useOtel)
	authjwt.InitAuth()

	httpClient := network.SetupHTTPClient(useOtel)
	config.SetMSConfig(httpClient)

	StartServer(memcacheClient, useOtel)
}

func StartServer(cacheClient cache.CacheClient, useOtel bool) {
	app := server.NewAPIServer(":8080")

	router := routes.GetRoutes(cacheClient)
	app.SetRouter(router)

	// Default middlwares
	app.SetMiddlewares(middleware.RecoverMiddleware)
	app.SetMiddlewares(middleware.RequestLoggerMiddleware)
	app.SetMiddlewares(middleware.CorsMiddleware)

	if useOtel {
		app.SetMiddlewares(middleware.OTelMiddleware)
	}

	app.Run()
}
