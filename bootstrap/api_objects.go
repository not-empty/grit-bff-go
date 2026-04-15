package bootstrap

import (
	"sync"

	"github.com/not-empty/grit-bff/api"
	"github.com/not-empty/grit-bff/config"
)

type APIs struct {
	// Example
	ExampleApi *api.BaseApi
}

var (
	apisInstance *APIs
	once         sync.Once
)

func GetAPIs() *APIs {
	once.Do(func() {
		reqState := config.GetMSRequestState()

		apisInstance = &APIs{
			ExampleApi: api.NewBaseApi(reqState, "example", "example"),
		}
	})

	return apisInstance
}
