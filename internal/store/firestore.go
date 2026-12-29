package store

import (
	"context"
	"errors"
	"fmt"

	"cloud.google.com/go/firestore"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"envdash/internal/config"
)

// ErrNotFound indicates that the requested document does not exist.
var ErrNotFound = errors.New("not found")

// DB owns the shared Firestore connection.
type DB struct {
	*firestore.Client
}

// New initializes a Firestore client for the configured project.
func New(ctx context.Context, cfg config.DatabaseConfig) (*DB, error) {
	client, err := firestore.NewClient(ctx, cfg.FirebaseProjectID)
	if err != nil {
		return nil, fmt.Errorf("create firestore client: %w", err)
	}
	return &DB{Client: client}, nil
}

// Ping performs a lightweight health check to verify Firestore connectivity.
// In firestore, even if the "ping" document doesn't exist, a 'NotFound'
// response proves that we can reach the database server.
func (db *DB) Ping(ctx context.Context) error {
	_, err := db.Collection("_health").Doc("ping").Get(ctx)

	// If the error is only that the doc is missing, the connection is actually OK.
	if status.Code(err) == codes.NotFound {
		return nil
	}
	return err
}
