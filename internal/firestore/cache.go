package firestore

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"cloud.google.com/go/firestore"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// CacheEntry defines the structure for storing temporary data in Firestore.
type CacheEntry struct {
	Data      []byte    `firestore:"data"`
	ExpiresAt time.Time `firestore:"expires_at"`
}

// CacheRepo handles persistence for cache documents.
type CacheRepo struct {
	client *firestore.Client
}

func (r *CacheRepo) Purge(ctx context.Context) error {
	docs, err := r.client.Collection(collectionCache).
		Where("expires_at", "<", time.Now()).
		Documents(ctx).
		GetAll()
	if err != nil {
		return fmt.Errorf("cache purge query failed: %w", err)
	}
	if len(docs) == 0 {
		return nil
	}

	bw := r.client.BulkWriter(ctx)
	for _, doc := range docs {
		if _, err := bw.Delete(doc.Ref); err != nil {
			slog.Error("failed to delete cache", slog.Any("err", err))
		}
	}
	bw.End()

	slog.Info("cache purge completed", slog.Int("deleted", len(docs)))
	return nil
}

// NewCacheRepo creates a new CacheRepo backed by the given Firestore instance.
func NewCacheRepo(fs *Firestore) *CacheRepo {
	return &CacheRepo{client: fs.client}
}

// SetCache stores data in the cache collection with a specified TTL.
func (r *CacheRepo) SetCache(ctx context.Context, key string, data []byte, ttl time.Duration) error {
	entry := CacheEntry{
		Data:      data,
		ExpiresAt: time.Now().Add(ttl),
	}
	_, err := r.client.Collection(collectionCache).Doc(key).Set(ctx, entry)
	if err != nil {
		return fmt.Errorf("cache set failed for key %s: %w", key, err)
	}
	return nil
}

// GetCache retrieves data from Firestore if it exists and has not expired.
func (r *CacheRepo) GetCache(ctx context.Context, key string) ([]byte, bool, error) {
	doc, err := r.client.Collection(collectionCache).Doc(key).Get(ctx)
	if err != nil {
		if status.Code(err) == codes.NotFound {
			return nil, false, nil
		}
		return nil, false, fmt.Errorf("cache get failed for key %s: %w", key, err)
	}
	var entry CacheEntry
	if err := doc.DataTo(&entry); err != nil {
		return nil, false, fmt.Errorf("cache decode failed for key %s: %w", key, err)
	}
	if time.Now().After(entry.ExpiresAt) {
		if _, err := r.client.Collection(collectionCache).Doc(key).Delete(ctx); err != nil && status.Code(err) != codes.NotFound {
			slog.Warn("cache cleanup failed",
				slog.String("key", key),
				slog.Any("err", err),
			)
		}
		return nil, false, nil
	}
	return entry.Data, true, nil
}
