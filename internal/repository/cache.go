package repository

import (
	"context"
	"fmt"
	"time"

	"cloud.google.com/go/firestore"
)

// CacheEntry defines the structure for storing temporary data in Firestore.
type CacheEntry struct {
	Data      any       `firestore:"data"`
	ExpiresAt time.Time `firestore:"expires_at"`
}

// CacheRepo handles persistence for cache documents.
type CacheRepo struct {
	client *firestore.Client
}

// NewCacheRepo creates a new CacheRepo backed by the given Firestore instance.
func NewCacheRepo(fs *Firestore) *CacheRepo {
	return &CacheRepo{client: fs.client}
}

// SetCache stores data in the cache collection with a specified Time-To_live (TTL).
func (r *CacheRepo) SetCache(ctx context.Context, key string, data any, ttl time.Duration) error {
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
func (r *CacheRepo) GetCache(ctx context.Context, key string) (any, bool) {
	doc, err := r.client.Collection(collectionCache).Doc(key).Get(ctx)
	if err != nil {
		return nil, false
	}
	var entry CacheEntry
	if err := doc.DataTo(&entry); err != nil {
		return nil, false
	}
	// Check if the cache data is still valid
	if time.Now().After(entry.ExpiresAt) {
		return nil, false
	}
	return entry.Data, true
}
