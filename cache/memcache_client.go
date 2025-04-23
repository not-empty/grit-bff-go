package cache

import (
	"log"

	"github.com/bradfitz/gomemcache/memcache"
)

type CacheClient interface {
	Set(item *memcache.Item) error
	Get(key string) (*memcache.Item, error)
	Ping() error
}

var mc CacheClient

func MemcacheConnect(host string) CacheClient {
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

func GetMemcacheClient() CacheClient {
	return mc
}
