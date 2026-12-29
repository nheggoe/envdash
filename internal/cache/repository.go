package cache

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"cloud.google.com/go/firestore"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const collection = "cache"

// Repository defines storage operations for cached responses.
type Repository interface {
	Purge(ctx context.Context) error
	SetCache(ctx context.Context, key string, data []byte, ttl time.Duration) error
	GetCache(ctx context.Context, key string) ([]byte, bool, error)
}

// CacheEntry defines the structure for storing temporary data in Firestore.
type CacheEntry struct {
	Data      []byte    `firestore:"data"`
	ExpiresAt time.Time `firestore:"expires_at"`
}

// FirestoreRepository handles persistence for cache documents.
type FirestoreRepository struct {
	client *firestore.Client
}

var _ Repository = (*FirestoreRepository)(nil)

// NewFirestoreRepository uses the shared Firestore client.
func NewFirestoreRepository(client *firestore.Client) *FirestoreRepository {
	return &FirestoreRepository{client: client}
}

func (r *FirestoreRepository) Purge(ctx context.Context) error {
	docs, err := r.client.Collection(collection).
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

// SetCache stores data in the cache collection with a specified TTL.
func (r *FirestoreRepository) SetCache(ctx context.Context, key string, data []byte, ttl time.Duration) error {
	entry := CacheEntry{
		Data:      data,
		ExpiresAt: time.Now().Add(ttl),
	}
	_, err := r.client.Collection(collection).Doc(key).Set(ctx, entry)
	if err != nil {
		return fmt.Errorf("cache set failed for key %s: %w", key, err)
	}
	return nil
}

// GetCache retrieves data from Firestore if it exists and has not expired.
func (r *FirestoreRepository) GetCache(ctx context.Context, key string) ([]byte, bool, error) {
	doc, err := r.client.Collection(collection).Doc(key).Get(ctx)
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
		if _, err := r.client.Collection(collection).Doc(key).Delete(ctx); err != nil && status.Code(err) != codes.NotFound {
			slog.Warn("cache cleanup failed",
				slog.String("key", key),
				slog.Any("err", err),
			)
		}
		return nil, false, nil
	}
	return entry.Data, true, nil
}
