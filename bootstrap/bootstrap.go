package bootstrap

import (
	"log"

	"github.com/not-empty/grit-bff/api"
	"github.com/not-empty/grit-bff/cache"
	"github.com/not-empty/grit-bff/config"
	"github.com/not-empty/grit-bff/domains/auth"
	"github.com/not-empty/grit-bff/domains/example"

	authjwt "github.com/not-empty/grit-bff/util/auth_jwt"
)

func GetAuthControllerInstance(cacheClient cache.CacheClient) *auth.Controller {
	jwtInstance, err := authjwt.GetJwtManager()
	if err != nil {
		log.Fatalln("jwt was not instanciated")
	}

	authService := &auth.Service{
		Cache:      cacheClient,
		JwtManager: jwtInstance,
	}

	return auth.NewController(authService)
}

func GetExampleControllerInstance(cacheClient cache.CacheClient) *example.Controller {
	jwtInstance, err := authjwt.GetJwtManager()
	if err != nil {
		log.Fatalln("jwt was not instanciated")
	}

	exampleService := &example.Service{
		Api:        api.NewBaseApi[example.Example](config.GetMSRequestState(), "example", "example"),
		Cache:      cacheClient,
		JwtManager: jwtInstance,
	}

	return example.NewController(exampleService)
}
