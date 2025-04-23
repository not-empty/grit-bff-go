package config

import (
	"os"

	gritrequester "github.com/not-empty/grit-requester"
)

var confs gritrequester.StaticConfig

var requestState *gritrequester.RequesterObj

func SetMSConfig() {
	confs = gritrequester.StaticConfig{}

	confs.Set("user", gritrequester.MSAuthConf{
		Token:   os.Getenv("SERVICE_USER_TOKEN"),
		Secret:  os.Getenv("SERVICE_USER_SECRET"),
		Context: os.Getenv("SERVICE_USER_CONTEXT"),
		BaseUrl: os.Getenv("SERVICE_USER_URL"),
	})

	requestState = gritrequester.NewRequestObj(confs)
}

func GetMSRequestState() *gritrequester.RequesterObj {
	return requestState
}
