package example

import (
	"github.com/not-empty/grit-bff/api"
	"github.com/not-empty/grit-bff/cache"
)

type ServiceInterface interface {
	Add(example ExampleRegister) (response any, err error)
}

type Service struct {
	Cache cache.CacheClient
	Api   api.BaseApiInterface[Example]
}

func (s *Service) Add(example ExampleRegister) (response any, err error) {
	return s.Api.Create(example)
}
