package middleware

import (
	"context"
	"net/http"
	"strings"

	authjwt "github.com/not-empty/grit-bff/util/auth_jwt"
)

type contextKey string

const ReferenceIDKey contextKey = "referenceID"

func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
			http.Error(w, "Missing or invalid Authorization header", http.StatusUnauthorized)
			return
		}

		jwtManager, err := authjwt.GetJwtManager()
		if err != nil {
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}

		token := strings.TrimPrefix(authHeader, "Bearer ")

		referenceID, _, err := jwtManager.ValidateToken(token, false)
		if err != nil {
			http.Error(w, "Invalid or expired token", http.StatusUnauthorized)
			return
		}

		if referenceID == "" {
			http.Error(w, "Invalid token payload", http.StatusUnauthorized)
			return
		}

		ctx := context.WithValue(r.Context(), ReferenceIDKey, referenceID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
