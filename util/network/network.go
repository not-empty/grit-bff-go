// arquivo: util/network/client.go
package network

import (
	"fmt"
	"net"
	"net/http"
	"time"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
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

func SetupHTTPClient(useOtel bool) *http.Client {
	if !useOtel {
		return &http.Client{
			Transport: baseTransport,
			Timeout:   30 * time.Second,
		}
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
