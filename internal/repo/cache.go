package repo

import (
	"context"
	"time"
)

type CacheRepo interface {
	Purge(ctx context.Context) error
	SetCache(ctx context.Context, key string, data []byte, ttl time.Duration) error
	GetCache(ctx context.Context, key string) ([]byte, bool, error)
}
