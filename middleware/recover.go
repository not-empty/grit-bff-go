package middleware

import (
	"log"
	"net/http"
	"runtime/debug"
)

// Middleware para capturar panics
func RecoverMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				// Loga o erro e a stack trace
				log.Printf("Recovered from panic: %v\n%s", rec, debug.Stack())

				// Retorna erro 500 para o cliente
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}
