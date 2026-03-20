package cache

import (
	"context"
	"fmt"

	"github.com/bradfitz/gomemcache/memcache"
)

type CacheClient interface {
	Set(ctx context.Context, item *memcache.Item) error
	Get(ctx context.Context, key string) (*memcache.Item, error)
	Ping() error
	Delete(ctx context.Context, key string) error
}

func MemcacheConnect(host string, useOTEL bool) (CacheClient, error) {
	var client CacheClient

	if useOTEL {
		client = NewOtelCache(host)
	} else {
		client = NewSimpleCache(host)
	}

	if err := client.Ping(); err != nil {
		return nil, fmt.Errorf("error connecting to memcache instance: %w", err)
	}

	return client, nil
}
