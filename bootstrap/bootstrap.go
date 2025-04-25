package bootstrap

import (
	"log"

	"github.com/not-empty/grit-bff/api"
	"github.com/not-empty/grit-bff/cache"
	"github.com/not-empty/grit-bff/config"
	"github.com/not-empty/grit-bff/domains/user"
	authjwt "github.com/not-empty/grit-bff/util/auth_jwt"
)

func GetUserControllerInstance(cacheClient cache.CacheClient) *user.UserController {
	jwtInstance, err := authjwt.GetJwtManager()
	if err != nil {
		log.Fatalln("jwt was not instanciated")
	}

	userService := &user.UserService{
		Api:        api.NewBaseApi[user.User](config.GetMSRequestState(), "user", "user"),
		Cache:      cacheClient,
		JwtManager: jwtInstance,
	}

	return user.NewUserController(userService)
}
