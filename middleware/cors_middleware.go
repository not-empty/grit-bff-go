package middleware

import (
	"encoding/json"
	"net/http"
	"os"
	"strings"
)

type ContextOriginKey struct {
	Origin string
}

func CorsMiddleware(next http.Handler) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		accessMethods := "POST, GET, OPTIONS, PUT, DELETE, PATCH"
		accessHeaders := "Content-Type, X-auth-token, Accept, Accept-Language, Authorization, X-Requested-With, Context, Suffix"

		origin := removeHTTPPrefix(r.Header.Get("Origin"))
		if origin != "" && isOriginAllowed(origin) {
			w.Header().Set("Access-Control-Allow-Origin", r.Header.Get("Origin"))
		}

		w.Header().Set("Access-Control-Allow-Methods", accessMethods)
		w.Header().Set("Access-Control-Allow-Headers", accessHeaders)
		w.Header().Set("Access-Control-Allow-Credentials", "true")
		w.Header().Set("Access-Control-Max-Age", "86400")

		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Strict-Transport-Security", "max-age=63072000; includeSubDomains")
		w.Header().Set("Content-Security-Policy", "default-src 'none'")

		if r.Method == http.MethodOptions {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(map[string]string{
				"method": "OPTIONS",
			})
			return
		}

		next.ServeHTTP(w, r)
	})
}

func isOriginAllowed(origin string) bool {
	var allowedOrigins []string = strings.Split(os.Getenv("CORS_ENDPOINTS"), ",")

	for _, allowedOrigin := range allowedOrigins {
		if checkDomain(origin, allowedOrigin) {
			return true
		}
	}
	return false
}

func checkDomain(origin string, allowedOrigin string) bool {
	if allowedOrigin == "*" {
		return true
	}

	if strings.HasPrefix(allowedOrigin, "*.") {
		return strings.HasSuffix(origin, allowedOrigin[1:])
	}

	return origin == allowedOrigin
}

func removeHTTPPrefix(url string) string {
	if strings.HasPrefix(url, "https://") {
		return strings.TrimPrefix(url, "https://")
	}

	return strings.TrimPrefix(url, "http://")
}
