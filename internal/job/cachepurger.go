package job

import (
	"context"
	"envdash/internal/repo"
	"envdash/internal/util"
	"log/slog"
	"time"
)

type CachePurger struct {
	ticker *time.Ticker
	repo   repo.CacheRepo
}

func NewCachePurger(interval time.Duration, repo repo.CacheRepo) *CachePurger {
	util.MustNotNil("cache purger")("cache repository", repo)
	slog.Info("cache purger created", "interval", interval)
	return &CachePurger{
		ticker: time.NewTicker(interval),
		repo:   repo,
	}
}

func (job *CachePurger) Start(ctx context.Context) {
	defer func() {
		if r := recover(); r != nil {
			slog.Error("cache purger panicked", "panic", r)
		}
	}()

	defer job.ticker.Stop()
	slog.Info("cache purger started")
	for {
		select {
		case <-job.ticker.C:
			func() {
				ctx, cancel := context.WithTimeout(ctx, 4*time.Second) //nolint:mnd
				defer cancel()

				if err := job.repo.Purge(ctx); err != nil {
					slog.Error("failed to purge cache", "err", err)
				}
			}()
		case <-ctx.Done():
			slog.Info("cache purger stopped")
			return
		}
	}
}
