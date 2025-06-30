package cache

import (
	"fmt"

	"github.com/bradfitz/gomemcache/memcache"
)

type CacheClient interface {
	Set(item *memcache.Item) error
	Get(key string) (*memcache.Item, error)
	Delete(key string) error
	Ping() error
}

// MemcacheConnect tries to connect and returns the client or an error
func MemcacheConnect(host string) (CacheClient, error) {
	client := memcache.New(host)

	if err := client.Ping(); err != nil {
		return nil, fmt.Errorf("error connecting to memcache instance: %w", err)
	}

	return client, nil
}
