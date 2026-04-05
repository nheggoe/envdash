package job

import (
	"context"
	"envdash/internal/repo"
	"envdash/internal/util"
	"log/slog"
	"time"
)

type CachePurgingJob struct {
	ticker *time.Ticker
	repo   repo.CacheRepo
}

func NewCachePurgingJob(interval time.Duration, repo repo.CacheRepo) *CachePurgingJob {
	util.MustNotNil("cache purging job")("cache repository", repo)
	slog.Info("cache purging job created", "interval", interval)
	return &CachePurgingJob{
		ticker: time.NewTicker(interval),
		repo:   repo,
	}
}

func (job *CachePurgingJob) Start(ctx context.Context) {
	defer job.ticker.Stop()
	slog.Info("cache purging job started")
	for {
		select {
		case <-job.ticker.C:
			err := job.repo.Purge(ctx)
			if err != nil {
				slog.Error("failed to purge cache", "err", err)
			}
		case <-ctx.Done():
			slog.Info("cache purging job stopped")
			return
		}
	}
}
