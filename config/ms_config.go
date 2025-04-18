package config

import gritrequester "github.com/not-empty/grit-requester"

var confs gritrequester.StaticConfig

var requestState *gritrequester.RequesterObj

func SetMSConfig() {
	confs = gritrequester.StaticConfig{}

	confs.Set("user", gritrequester.MSAuthConf{
		Token:   "ca61edc28eec077535ecee6b764083da8d9185699d13d998f982f07eee902d30",
		Secret:  "29455d2ec8d2dfef13433c081b58f8b4ef3bce8b1f830e4ee7f81d2982fb1c9b",
		Context: "test",
		BaseUrl: "http://localhost:8001",
	})

	requestState = gritrequester.NewRequestObj(confs)
}

func GetMSRequestState() *gritrequester.RequesterObj {
	return requestState
}
