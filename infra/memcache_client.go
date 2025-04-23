package infra

import (
	"log"

	"github.com/bradfitz/gomemcache/memcache"
)

var mc *memcache.Client

func MemcacheConnect(host string) *memcache.Client {
	if mc != nil {
		return mc
	}

	mc = memcache.New(host)

	err := mc.Ping()
	if err != nil {
		log.Fatalln("Error to conect to memcache instance", err.Error())
	}

	return mc
}

func GetMemcacheClient() *memcache.Client {
	return mc
}
