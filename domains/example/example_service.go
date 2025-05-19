package example

import (
	"github.com/not-empty/grit-bff/api"
	"github.com/not-empty/grit-bff/cache"

	authjwt "github.com/not-empty/grit-bff/util/auth_jwt"
)

type ServiceInterface interface {
	Add(example ExampleRegister) (response any, err error)
}

type Service struct {
	Cache      cache.CacheClient
	Api        api.BaseApiInterface[Example]
	JwtManager authjwt.JwtManager
}

func (s *Service) Add(example ExampleRegister) (response any, err error) {
	return s.Api.Create(example)
}
