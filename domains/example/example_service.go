package example

import (
	"github.com/not-empty/grit-bff/api"
	"github.com/not-empty/grit-bff/cache"

	gritrequester "github.com/not-empty/grit-requester"
)

type ServiceInterface interface {
	Add(example ExampleRegister) (response gritrequester.ResponseData[api.CreateResponse], err error)
	List() (response gritrequester.ResponseData[[]Example], err error)
}

type Service struct {
	Cache cache.CacheClient
	Api   *api.BaseApi
}

func (s *Service) Add(example ExampleRegister) (response gritrequester.ResponseData[api.CreateResponse], err error) {
	return api.Create(s.Api, example)
}

func (s *Service) List() (response gritrequester.ResponseData[[]Example], err error) {
	filters := ""
	return api.List[Example](s.Api, filters)
}
