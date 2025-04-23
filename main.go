package main

import (
	"log"
	"os"

	"github.com/joho/godotenv"
	"github.com/not-empty/grit-bff/cache"
	"github.com/not-empty/grit-bff/config"
	"github.com/not-empty/grit-bff/middleware"
	"github.com/not-empty/grit-bff/routes"
	"github.com/not-empty/grit-bff/server"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatalln("Error loading .env file")
	}

	memcacheClient, err := cache.MemcacheConnect(os.Getenv("MEMCACHE_HOST"))
	if err != nil {
		log.Fatalln("Error to connect to memcache")
	}

	config.SetMSConfig()
	app := server.NewAPIServer(":8080")
	router := routes.GetRoutes(memcacheClient)
	app.SetRouter(router)

	app.SetMiddlewares(middleware.RecoverMiddleware)
	app.SetMiddlewares(middleware.RequestLoggerMiddleware)
	app.SetMiddlewares(middleware.CorsMiddleware)

	app.Run()
}
