package cache

import (
	"context"

	"github.com/bradfitz/gomemcache/memcache"
)

type SimpleCache struct {
	client *memcache.Client
}

func NewSimpleCache(host string) *SimpleCache {
	return &SimpleCache{
		client: memcache.New(host),
	}
}

func (c *SimpleCache) Get(ctx context.Context, key string) (*memcache.Item, error) {
	return c.client.Get(key)
}

func (c *SimpleCache) Set(ctx context.Context, item *memcache.Item) error {
	return c.client.Set(item)
}

func (c *SimpleCache) Delete(ctx context.Context, key string) error {
	return c.client.Delete(key)
}

func (c *SimpleCache) Ping() error {
	return c.client.Ping()
}
