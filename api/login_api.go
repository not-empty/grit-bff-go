package api

import (
	"net/http"

	gritrequester "github.com/not-empty/grit-requester"
)

type LoginApiInterface[T any] interface {
	Login(string) (T, error)
}

type LoginApi[T any] struct {
	State       *gritrequester.RequesterObj
	ServiceName string
	DomainName  string
}

func NewLoginApi[T any](
	state *gritrequester.RequesterObj,
	serviceName string,
	domainName string,
) LoginApiInterface[T] {
	return &LoginApi[T]{
		State:       state,
		ServiceName: serviceName,
		DomainName:  domainName,
	}
}

func (la *LoginApi[T]) Login(email string) (T, error) {
	return gritrequester.DoMsRequest[T](
		la.State,
		gritrequester.MsRequest{
			MSName: la.ServiceName,
			Method: http.MethodPost,
			Path:   "/" + la.DomainName + "/login",
			Body:   nil,
		},
		true,
	)
}
