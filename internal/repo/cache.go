package repo

import (
	"context"
	"time"
)

type CacheRepo interface {
	SetCache(ctx context.Context, key string, data any, ttl time.Duration) error
	GetCache(ctx context.Context, key string) (any, bool)
}
