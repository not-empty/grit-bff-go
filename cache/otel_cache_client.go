package cache

import (
	"context"

	"github.com/bradfitz/gomemcache/memcache"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

type OtelCache struct {
	client *memcache.Client
	tracer trace.Tracer
}

func NewOtelCache(host string) *OtelCache {
	return &OtelCache{
		client: memcache.New(host),
		tracer: otel.Tracer("memcache-client"),
	}
}

func (c *OtelCache) Get(ctx context.Context, key string) (*memcache.Item, error) {
	_, span := c.tracer.Start(ctx, "Memcache GET")
	defer span.End()

	span.SetAttributes(
		attribute.String("db.system", "memcached"),
		attribute.String("db.operation", "GET"),
		attribute.String("db.cache.key", key),
	)

	return c.client.Get(key)
}

func (c *OtelCache) Set(ctx context.Context, item *memcache.Item) error {
	_, span := c.tracer.Start(ctx, "Memcache SET")
	defer span.End()

	span.SetAttributes(
		attribute.String("db.system", "memcached"),
		attribute.String("db.operation", "SET"),
		attribute.String("db.cache.key", item.Key),
	)

	return c.client.Set(item)
}

func (c *OtelCache) Delete(ctx context.Context, key string) error {
	_, span := c.tracer.Start(ctx, "Memcache DELETE")
	defer span.End()

	span.SetAttributes(
		attribute.String("db.system", "memcached"),
		attribute.String("db.operation", "DELETE"),
		attribute.String("db.cache.key", key),
	)

	return c.client.Delete(key)
}

func (c *OtelCache) Ping() error {
	return c.client.Ping()
}
