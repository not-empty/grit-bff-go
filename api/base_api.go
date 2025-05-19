package api

import (
	"net/http"

	gritrequester "github.com/not-empty/grit-requester"
)

type BaseApi struct {
	State       *gritrequester.RequesterObj
	ServiceName string
	DomainName  string
}

type CreateResponse struct {
	ID string `json:"id"`
}

func NewBaseApi(
	State *gritrequester.RequesterObj,
	ServiceName string,
	DomainName string,
) *BaseApi {
	return &BaseApi{
		State:       State,
		ServiceName: ServiceName,
		DomainName:  DomainName,
	}
}

func List[T any](
	base *BaseApi,
	filters string,
) (gritrequester.ResponseData[[]T], error) {
	return gritrequester.DoMsRequest[[]T](
		base.State,
		gritrequester.MsRequest{
			MSName: base.ServiceName,
			Method: http.MethodGet,
			Path:   "/" + base.DomainName + "/list" + filters,
			Body:   nil,
		},
		true,
	)
}

type BulkPayload struct {
	IDs []string `json:"ids"`
}

func Bulk[T any](
	base *BaseApi,
	ids []string,
) (gritrequester.ResponseData[[]T], error) {
	return gritrequester.DoMsRequest[[]T](
		base.State,
		gritrequester.MsRequest{
			MSName: base.ServiceName,
			Method: http.MethodPost,
			Path:   "/" + base.DomainName + "/bulk",
			Body:   BulkPayload{IDs: ids},
		},
		true,
	)
}

func GetOne[T any](
	base *BaseApi,
	id string,
) (gritrequester.ResponseData[T], error) {
	return gritrequester.DoMsRequest[T](
		base.State,
		gritrequester.MsRequest{
			MSName: base.ServiceName,
			Method: http.MethodGet,
			Path:   "/" + base.DomainName + "/detail/" + id,
			Body:   nil,
		},
		true,
	)
}

func Create(
	base *BaseApi,
	data any,
) (gritrequester.ResponseData[CreateResponse], error) {
	return gritrequester.DoMsRequest[CreateResponse](
		base.State,
		gritrequester.MsRequest{
			MSName: base.ServiceName,
			Method: http.MethodPost,
			Path:   "/" + base.DomainName + "/add",
			Body:   data,
		},
		true,
	)
}

func Update[T any](
	base *BaseApi,
	id string,
	data any,
) (gritrequester.ResponseData[T], error) {
	return gritrequester.DoMsRequest[T](
		base.State,
		gritrequester.MsRequest{
			MSName: base.ServiceName,
			Method: http.MethodPatch,
			Path:   "/" + base.DomainName + "/edit/" + id,
			Body:   data,
		},
		true,
	)
}

func Delete[T any](
	base *BaseApi,
	id string,
) (gritrequester.ResponseData[T], error) {
	return gritrequester.DoMsRequest[T](
		base.State,
		gritrequester.MsRequest{
			MSName: base.ServiceName,
			Method: http.MethodDelete,
			Path:   "/" + base.DomainName + "/delete/" + id,
			Body:   nil,
		},
		true,
	)
}

func Custom[T any](
	base *BaseApi,
	path string,
	method string,
	body any,
) (gritrequester.ResponseData[T], error) {
	return gritrequester.DoMsRequest[T](
		base.State,
		gritrequester.MsRequest{
			MSName: base.ServiceName,
			Method: method,
			Path:   "/" + base.DomainName + path,
			Body:   body,
		},
		true,
	)
}
