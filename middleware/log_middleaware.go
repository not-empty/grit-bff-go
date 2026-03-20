package middleware

import (
	"log"
	"net/http"
	"os"
	"time"
)

func RequestLoggerMiddleware(next http.Handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if os.Getenv("LOG_ALL_REQUEST") == "false" {
			next.ServeHTTP(w, r)
			return
		}

		start := time.Now().UTC()

		next.ServeHTTP(w, r)

		duration := time.Since(start)
		log.Printf("Method %s, Path: %s took %s", r.Method, r.URL.Path, duration)
	}
}
