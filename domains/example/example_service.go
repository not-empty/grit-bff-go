package example

import (
	"context"
	"net/http"

	"github.com/not-empty/grit-bff/api"
	"github.com/not-empty/grit-bff/cache"
	"github.com/not-empty/grit-bff/models"
	customerror "github.com/not-empty/grit-bff/server/custom_error"

	gritrequester "github.com/not-empty/grit-requester"
)

type ServiceInterface interface {
	Add(ctx context.Context, example models.ExampleRegister) (gritrequester.ResponseData[api.CreateResponse], error)
	List(ctx context.Context) (gritrequester.ResponseData[[]models.Example], error)
	Get(ctx context.Context, ID string) (gritrequester.ResponseData[models.Example], error)
}

type Service struct {
	Cache cache.CacheClient
	Api   *api.BaseApi
}

func (s *Service) Add(ctx context.Context, example models.ExampleRegister) (gritrequester.ResponseData[api.CreateResponse], error) {
	return api.Create(
		ctx,
		s.Api,
		example,
	)
}

func (s *Service) List(ctx context.Context) (gritrequester.ResponseData[[]models.Example], error) {
	filters := ""
	return api.List[models.Example](
		ctx,
		s.Api,
		filters,
	)
}

func (s *Service) Get(ctx context.Context, ID string) (gritrequester.ResponseData[models.Example], error) {
	response, err := api.GetOne[models.Example](
		ctx,
		s.Api,
		ID,
		"?fields=id",
	)

	if err == nil && response.Data.ID == "" {
		return response, &customerror.CustomError{
			StatusCode: http.StatusNotFound,
			Message:    "Not found",
		}
	}

	return response, err
}
