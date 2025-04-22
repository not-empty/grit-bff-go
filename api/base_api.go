package api

import (
	"net/http"

	gritrequester "github.com/not-empty/grit-requester"
)

type BaseApiInterface[T any] interface {
	Create(data any) (any, error)
	Delete(id string) (any, error)
	GetOne(id string) (T, error)
	List(string) ([]T, error)
	Update(id string, data any) (any, error)
}

type BaseApi[T any] struct {
	State       *gritrequester.RequesterObj
	ServiceName string
	DomainName  string
}

func NewBaseApi[T any](
	State *gritrequester.RequesterObj,
	ServiceName string,
	DomainName string,
) *BaseApi[T] {
	return &BaseApi[T]{
		State:       State,
		ServiceName: ServiceName,
		DomainName:  DomainName,
	}
}

func (a *BaseApi[T]) List(
	filters string,
) ([]T, error) {
	return gritrequester.DoMsRequest[[]T](
		a.State,
		gritrequester.MsRequest{
			MSName: a.ServiceName,
			Method: http.MethodGet,
			Path:   "/" + a.DomainName + "/list" + filters,
			Body:   nil,
		},
		true,
	)
}

func (a *BaseApi[T]) GetOne(id string) (T, error) {
	return gritrequester.DoMsRequest[T](
		a.State,
		gritrequester.MsRequest{
			MSName: a.ServiceName,
			Method: http.MethodGet,
			Path:   "/" + a.DomainName + "/detail/" + id,
			Body:   nil,
		},
		true,
	)
}

func (a *BaseApi[T]) Create(data any) (any, error) {
	return gritrequester.DoMsRequest[any](
		a.State,
		gritrequester.MsRequest{
			MSName: a.ServiceName,
			Method: http.MethodPost,
			Path:   "/" + a.DomainName + "/add",
			Body:   data,
		},
		true,
	)
}

func (a *BaseApi[T]) Update(id string, data any) (any, error) {
	return gritrequester.DoMsRequest[any](
		a.State,
		gritrequester.MsRequest{
			MSName: a.ServiceName,
			Method: http.MethodPatch,
			Path:   "/" + a.DomainName + "/edit/" + id,
			Body:   data,
		},
		true,
	)
}

func (a *BaseApi[T]) Delete(id string) (any, error) {
	return gritrequester.DoMsRequest[[]T](
		a.State,
		gritrequester.MsRequest{
			MSName: a.ServiceName,
			Method: http.MethodDelete,
			Path:   "/" + a.DomainName + "/delete/" + id,
			Body:   nil,
		},
		true,
	)
}
