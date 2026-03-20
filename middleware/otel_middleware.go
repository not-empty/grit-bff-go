package middleware

import (
	"fmt"
	"net/http"
	"regexp"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

var idRegexp = regexp.MustCompile(`(/)[0-9A-Z]{26}(/|$)`)

func OTelMiddleware(next http.Handler) http.HandlerFunc {
	enrichSpanHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		span := trace.SpanFromContext(r.Context())
		cleanPath := idRegexp.ReplaceAllString(r.URL.Path, "/{id}$2")

		span.SetAttributes(
			attribute.String("transaction.name", cleanPath),
			attribute.String("http.target", r.URL.Path),
		)

		next.ServeHTTP(w, r)
	})

	return otelhttp.NewHandler(enrichSpanHandler, "http_server",
		otelhttp.WithSpanNameFormatter(func(operation string, r *http.Request) string {
			cleanPath := idRegexp.ReplaceAllString(r.URL.Path, "/{id}$2")
			return fmt.Sprintf("%s %s", r.Method, cleanPath)
		}),
	).ServeHTTP
}
