package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/joho/godotenv"
	"github.com/not-empty/grit-bff/cache"
	"github.com/not-empty/grit-bff/middleware"
	"github.com/not-empty/grit-bff/routes"
	"github.com/not-empty/grit-bff/server"
	authjwt "github.com/not-empty/grit-bff/util/auth_jwt"
	"github.com/not-empty/grit-bff/util/logger"
	"github.com/not-empty/grit-bff/util/metrics"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

func initConfig() {
	if err := godotenv.Load(); err != nil {
		log.Fatalln("Error loading .env file")
	}
}

func initObservability() func(context.Context) error {
	ctx := context.Background()
	shutdown, err := metrics.InitMetrics(ctx)
	if err != nil {
		logger.Error("main", "init_open_telemetry", "error to initialize open telemetry", err)
	}
	return shutdown
}

func initCache(useOtel bool) cache.CacheClient {
	client, err := cache.MemcacheConnect(os.Getenv("MEMCACHE_HOST"), useOtel)
	if err != nil {
		log.Fatalln("Error connecting to memcache:", err)
	}
	return client
}

func initAuth() {
	jwtManager, err := authjwt.NewDefaultJwtManager()
	if err != nil {
		log.Fatalln("Error initializing jwt manager:", err)
	}
	authjwt.SetJwtManager(jwtManager)
}

func setupHTTPClient(useOtel bool) *http.Client {
	if !useOtel {
		return &http.Client{Transport: baseTransport, Timeout: 30 * time.Second}
	}

	otelTransport := otelhttp.NewTransport(
		baseTransport,
		otelhttp.WithSpanNameFormatter(func(operation string, r *http.Request) string {
			return fmt.Sprintf("MS Call: %s %s%s", r.Method, r.URL.Host, r.URL.Path)
		}),
	)

	return &http.Client{
		Transport: otelTransport,
		Timeout:   30 * time.Second,
	}
}

func startServer(cacheClient cache.CacheClient, useOtel bool) {
	app := server.NewAPIServer(":8080")

	router := routes.GetRoutes(cacheClient)
	app.SetRouter(router)

	// Middlewares padrão
	app.SetMiddlewares(middleware.RecoverMiddleware)
	app.SetMiddlewares(middleware.RequestLoggerMiddleware)
	app.SetMiddlewares(middleware.CorsMiddleware)

	if useOtel {
		app.SetMiddlewares(middleware.OTelMiddleware)
	}

	app.Run()
}
