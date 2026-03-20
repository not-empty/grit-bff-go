package middleware

import (
	"context"
	"net/http"
	"strings"

	authjwt "github.com/not-empty/grit-bff/util/auth_jwt"
)

func AuthNoRequiredMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("x-auth-token")
		if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
			ctx := context.WithValue(r.Context(), ContextKey{}, ContextKey{ReferenceID: ""})
			next.ServeHTTP(w, r.WithContext(ctx))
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
			referenceID = ""
		}

		ctx := context.WithValue(r.Context(), ContextKey{}, ContextKey{ReferenceID: referenceID})
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
