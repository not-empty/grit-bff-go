package main

import (
	"log"
	"os"

	"github.com/joho/godotenv"
	"github.com/not-empty/grit-bff/config"
	"github.com/not-empty/grit-bff/infra"
	"github.com/not-empty/grit-bff/middleware"
	"github.com/not-empty/grit-bff/routes"
	"github.com/not-empty/grit-bff/server"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	infra.MemcacheConnect(os.Getenv("MEMCACHE_HOST"))

	config.SetMSConfig()
	app := server.NewAPIServer(":8080")
	router := routes.GetRoutes()
	app.SetRouter(router)

	app.SetMiddlewares(middleware.RecoverMiddleware)
	app.SetMiddlewares(middleware.RequestLoggerMiddleware)
	app.SetMiddlewares(middleware.CorsMiddleware)

	app.Run()
}
