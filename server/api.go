package server

import (
	"log"
	"net/http"
)

type APIServer struct {
	addr        string
	router      *http.ServeMux
	middlewares []Middleware
}

func NewAPIServer(addr string) *APIServer {
	return &APIServer{
		addr:   addr,
		router: nil,
	}
}

func (s *APIServer) SetRouter(customRouter *http.ServeMux) {
	s.router = customRouter
}

func (s *APIServer) SetMiddlewares(middleware Middleware) {
	s.middlewares = append(s.middlewares, middleware)
}

func (s *APIServer) Run() error {
	middlewareChain := s.applyMiddlewareChain(s.middlewares...)

	server := http.Server{
		Addr:    s.addr,
		Handler: middlewareChain(s.router),
	}

	log.Printf("Server has started %s", s.addr)

	return server.ListenAndServe()
}

func RequestLoggerMiddleware(next http.Handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		log.Printf("Method %s, Path: %s", r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
	}
}

func RequireAuthMiddleware(next http.Handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token := r.Header.Get("Authorization")

		if token != "Bearer token" {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		next.ServeHTTP(w, r)
	}
}

type Middleware func(next http.Handler) http.HandlerFunc

func (s *APIServer) applyMiddlewareChain(middlewares ...Middleware) Middleware {
	return func(next http.Handler) http.HandlerFunc {
		for i := len(middlewares) - 1; i >= 0; i-- {
			next = middlewares[i](next)
		}

		return next.ServeHTTP
	}
}
