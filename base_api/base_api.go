package baseapi

import (
	"net/http"

	gritrequester "github.com/not-empty/grit-requester"
)

type BaseApi[T any] struct {
	State       *gritrequester.RequesterObj
	ServiceName string
	DomainName  string
}

func (a *BaseApi[T]) List() ([]T, error) {
	return gritrequester.DoMsRequest[[]T](
		a.State,
		gritrequester.MsRequest{
			MSName: a.ServiceName,
			Method: http.MethodGet,
			Path:   "/" + a.DomainName + "/list",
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

func (a *BaseApi[T]) Create(data T) (any, error) {
	return gritrequester.DoMsRequest[[]T](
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

func (a *BaseApi[T]) Update(id string, data T) (any, error) {
	return gritrequester.DoMsRequest[[]T](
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
