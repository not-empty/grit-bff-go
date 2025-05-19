package config

import (
	"os"

	gritrequester "github.com/not-empty/grit-requester"
)

var confs gritrequester.StaticConfig
var requestState *gritrequester.RequesterObj

func SetMSConfig() {
	confs = gritrequester.StaticConfig{}

	confs.Set("example", gritrequester.MSAuthConf{
		Token:   os.Getenv("SERVICE_EXAMPLE_TOKEN"),
		Secret:  os.Getenv("SERVICE_EXAMPLE_SECRET"),
		Context: os.Getenv("SERVICE_EXAMPLE_CONTEXT"),
		BaseUrl: os.Getenv("SERVICE_EXAMPLE_URL"),
	})

	requestState = gritrequester.NewRequestObj(confs)
}

func GetMSRequestState() *gritrequester.RequesterObj {
	return requestState
}
