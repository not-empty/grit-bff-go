package main

import (
	"context"
	"net"
	"net/http"
	"os"
	"time"

	"github.com/not-empty/grit-bff/config"
)

var baseTransport = &http.Transport{
	Proxy: http.ProxyFromEnvironment,
	DialContext: (&net.Dialer{
		Timeout:   30 * time.Second,
		KeepAlive: 30 * time.Second,
	}).DialContext,
	ForceAttemptHTTP2:     true,
	MaxIdleConns:          100,
	IdleConnTimeout:       90 * time.Second,
	TLSHandshakeTimeout:   10 * time.Second,
	ExpectContinueTimeout: 1 * time.Second,
	MaxIdleConnsPerHost:   20,
}

func main() {
	initConfig()

	useOtel := os.Getenv("USE_OTEL") == "true"
	if useOtel {
		shutdown := initObservability()
		defer shutdown(context.Background())
	}

	memcacheClient := initCache(useOtel)
	initAuth()

	httpClient := setupHTTPClient(useOtel)
	config.SetMSConfig(httpClient)

	startServer(memcacheClient, useOtel)
}
