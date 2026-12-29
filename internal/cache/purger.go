package cache

import (
	"context"
	"log/slog"
	"runtime/debug"
	"time"

	"envdash/internal/util"
)

type Purger struct {
	ticker *time.Ticker
	repo   Repository
}

func NewPurger(interval time.Duration, repo Repository) *Purger {
	util.MustNotNil("cache purger")("cache repository", repo)
	slog.Info("cache purger created", slog.Duration("interval", interval))
	return &Purger{
		ticker: time.NewTicker(interval),
		repo:   repo,
	}
}

func (job *Purger) Start(ctx context.Context) {
	defer func() {
		if r := recover(); r != nil {
			slog.Error("cache purger panicked",
				slog.Any("err", r),
				slog.String("stack", string(debug.Stack())),
			)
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
					slog.Error("failed to purge cache", slog.Any("err", err))
				}
			}()
		case <-ctx.Done():
			slog.Info("cache purger stopped")
			return
		}
	}
}
