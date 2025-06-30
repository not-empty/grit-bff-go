package example

import (
	"context"

	"github.com/not-empty/grit-bff/api"
	"github.com/not-empty/grit-bff/cache"

	gritrequester "github.com/not-empty/grit-requester"
)

type ServiceInterface interface {
	Add(ctx context.Context, example ExampleRegister) (gritrequester.ResponseData[api.CreateResponse], error)
	List(ctx context.Context) (gritrequester.ResponseData[[]Example], error)
}

type Service struct {
	Cache cache.CacheClient
	Api   *api.BaseApi
}

func (s *Service) Add(ctx context.Context, example ExampleRegister) (gritrequester.ResponseData[api.CreateResponse], error) {
	return api.Create(
		ctx,
		s.Api,
		example,
	)
}

func (s *Service) List(ctx context.Context) (gritrequester.ResponseData[[]Example], error) {
	filters := ""
	return api.List[Example](
		ctx,
		s.Api,
		filters,
	)
}
