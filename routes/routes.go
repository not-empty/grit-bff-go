package routes

import (
	"log"
	"net/http"

	"github.com/not-empty/grit-bff/api"
	"github.com/not-empty/grit-bff/cache"
	"github.com/not-empty/grit-bff/config"
	"github.com/not-empty/grit-bff/domains/user"
	"github.com/not-empty/grit-bff/middleware"
	authjwt "github.com/not-empty/grit-bff/util/auth_jwt"
)

func GetRoutes(cacheClient cache.CacheClient) *http.ServeMux {
	router := http.NewServeMux()

	jwtInstance, err := authjwt.GetJwtManager()
	if err != nil {
		log.Fatalln("jwt was not instanciated")
	}

	userService := &user.UserService{
		Api: api.NewBaseApi[user.User](
			config.GetMSRequestState(),
			"user",
			"user",
		),
		Cache:      cacheClient,
		JwtManager: jwtInstance,
	}

	userController := user.NewUserController(userService)

	router.Handle("POST /user/add", middleware.ClosedChain(userController.Register))
	router.HandleFunc("POST /auth/login", userController.Login)
	router.HandleFunc("POST /auth/refresh", userController.Refresh)

	return router
}
