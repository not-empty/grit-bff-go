package middleware

import "net/http"

func ClosedChain(handler http.HandlerFunc) http.Handler {
	return Chain(
		handler,
		AuthMiddleware,
	)
}

func NoAuthRequiredChain(handler http.HandlerFunc) http.Handler {
	return Chain(
		handler,
		AuthNoRequiredMiddleware,
	)
}

func Chain(handler http.Handler, middlewares ...func(http.Handler) http.Handler) http.Handler {
	for i := len(middlewares) - 1; i >= 0; i-- {
		handler = middlewares[i](handler)
	}
	return handler
}
