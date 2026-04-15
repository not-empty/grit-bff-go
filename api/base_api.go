package api

import (
	"context"
	"net/http"

	"github.com/not-empty/grit-bff/models"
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

type BulkPayload struct {
	IDs []string `json:"ids"`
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
	ctx context.Context,
	base *BaseApi,
	filters string,
) (gritrequester.ResponseData[[]T], error) {
	return gritrequester.DoMsRequest[[]T](
		ctx,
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

func ListDead[T any](
	ctx context.Context,
	base *BaseApi,
	filters string,
) (gritrequester.ResponseData[[]T], error) {
	return gritrequester.DoMsRequest[[]T](
		ctx,
		base.State,
		gritrequester.MsRequest{
			MSName: base.ServiceName,
			Method: http.MethodGet,
			Path:   "/" + base.DomainName + "/dead_list" + filters,
			Body:   nil,
		},
		true,
	)
}

func ListOne[T any](
	ctx context.Context,
	base *BaseApi,
	filters string,
) (gritrequester.ResponseData[T], error) {
	return gritrequester.DoMsRequest[T](
		ctx,
		base.State,
		gritrequester.MsRequest{
			MSName: base.ServiceName,
			Method: http.MethodGet,
			Path:   "/" + base.DomainName + "/list_one" + filters,
			Body:   nil,
		},
		true,
	)
}

func Bulk[T any](
	ctx context.Context,
	base *BaseApi,
	ids []string,
	fields string,
) (gritrequester.ResponseData[[]T], error) {
	return gritrequester.DoMsRequest[[]T](
		ctx,
		base.State,
		gritrequester.MsRequest{
			MSName: base.ServiceName,
			Method: http.MethodPost,
			Path:   "/" + base.DomainName + "/bulk" + fields,
			Body:   BulkPayload{IDs: ids},
		},
		true,
	)
}

func GetOne[T any](
	ctx context.Context,
	base *BaseApi,
	id string,
	params ...string,
) (gritrequester.ResponseData[T], error) {
	path := "/" + base.DomainName + "/detail/" + id
	if len(params) > 0 {
		path += params[0]
	}

	return gritrequester.DoMsRequest[T](
		ctx,
		base.State,
		gritrequester.MsRequest{
			MSName: base.ServiceName,
			Method: http.MethodGet,
			Path:   path,
			Body:   nil,
		},
		true,
	)
}

func Create(
	ctx context.Context,
	base *BaseApi,
	data any,
) (gritrequester.ResponseData[CreateResponse], error) {
	return gritrequester.DoMsRequest[CreateResponse](
		ctx,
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

func Update(
	ctx context.Context,
	base *BaseApi,
	id string,
	data any,
) error {
	_, err := gritrequester.DoMsRequest[any](
		ctx,
		base.State,
		gritrequester.MsRequest{
			MSName: base.ServiceName,
			Method: http.MethodPatch,
			Path:   "/" + base.DomainName + "/edit/" + id,
			Body:   data,
		},
		true,
	)

	return err
}

func Undelete(
	ctx context.Context,
	base *BaseApi,
	id string,
) error {
	_, err := gritrequester.DoMsRequest[any](
		ctx,
		base.State,
		gritrequester.MsRequest{
			MSName: base.ServiceName,
			Method: http.MethodPatch,
			Path:   "/" + base.DomainName + "/undelete/" + id,
		},
		true,
	)

	return err
}

func Delete(
	ctx context.Context,
	base *BaseApi,
	id string,
) error {
	_, err := gritrequester.DoMsRequest[any](
		ctx,
		base.State,
		gritrequester.MsRequest{
			MSName: base.ServiceName,
			Method: http.MethodDelete,
			Path:   "/" + base.DomainName + "/delete/" + id,
			Body:   nil,
		},
		true,
	)

	return err
}

func BulkAdd(
	ctx context.Context,
	base *BaseApi,
	data any,
) (any, error) {
	return gritrequester.DoMsRequest[any](
		ctx,
		base.State,
		gritrequester.MsRequest{
			MSName: base.ServiceName,
			Method: http.MethodPost,
			Path:   "/" + base.DomainName + "/bulk_add",
			Body:   data,
		},
		true,
	)
}

func SelectRaw[T any](
	ctx context.Context,
	base *BaseApi,
	query string,
	data any,
) (gritrequester.ResponseData[T], error) {
	body := models.SelectRaw{
		Query:  query,
		Params: data,
	}

	return gritrequester.DoMsRequest[T](
		ctx,
		base.State,
		gritrequester.MsRequest{
			MSName: base.ServiceName,
			Method: http.MethodPost,
			Path:   "/" + base.DomainName + "/select_raw",
			Body:   body,
		},
		true,
	)
}

func Custom[T any](
	ctx context.Context,
	base *BaseApi,
	path string,
	method string,
	body any,
) (gritrequester.ResponseData[T], error) {
	return gritrequester.DoMsRequest[T](
		ctx,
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
