package main

import (
	"github.com/not-empty/grit-bff/config"
	"github.com/not-empty/grit-bff/routes"
	"github.com/not-empty/grit-bff/server"
)

func main() {
	config.SetMSConfig()

	app := server.NewAPIServer(":8080")

	router := routes.GetRoutes()
	app.SetRouter(router)

	app.Run()
}
