package repository

import (
	"context"
	"fmt"
	"time"
)

// CacheEntry defines the structure for storing temporary data in Firestore.
type CacheEntry struct {
	Data      interface{} `firestore:"data"`
	ExpiresAt time.Time   `firestore:"expires_at"`
}

// SetCache stores data in the cache collection with a specified Time-To_live (TTL).
func (r *FirestoreRepository) SetCache(ctx context.Context, key string, data interface{}, ttl time.Duration) error {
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
func (r *FirestoreRepository) GetCache(ctx context.Context, key string) (interface{}, bool) {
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
