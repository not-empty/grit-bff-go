package config

import (
	"net/http"
	"os"

	gritrequester "github.com/not-empty/grit-requester"
)

var confs gritrequester.StaticConfig
var requestState *gritrequester.RequesterObj

func SetMSConfig(client *http.Client) {
	confs = gritrequester.StaticConfig{}

	confs.Set("example", gritrequester.MSAuthConf{
		Token:   os.Getenv("SERVICE_EXAMPLE_TOKEN"),
		Secret:  os.Getenv("SERVICE_EXAMPLE_SECRET"),
		Context: os.Getenv("SERVICE_EXAMPLE_CONTEXT"),
		BaseUrl: os.Getenv("SERVICE_EXAMPLE_URL"),
	})

	requestState = gritrequester.NewRequestObjWithClient(confs, client)
}

func GetMSRequestState() *gritrequester.RequesterObj {
	return requestState
}
