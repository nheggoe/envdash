package firestore

import (
	"context"
	"envdash/internal/config"
	"envdash/internal/repo"
	"fmt"

	"cloud.google.com/go/firestore"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Collection names used in Firestore to ensure consistency across the repository.
const (
	collectionAuthentication = "authentications"
	collectionRegistrations  = "registrations"
	collectionNotifications  = "notifications"
	collectionCache          = "cache"
	collectionHealth         = "_health"
)

// Firestore wraps a Firestore client and manages its lifecycle.
type Firestore struct {
	client *firestore.Client
}

// New initializes a Firestore client for the configured project.
func New(ctx context.Context, cfg config.DatabaseConfig) (*Firestore, error) {
	client, err := firestore.NewClient(ctx, cfg.FirebaseProjectID)
	if err != nil {
		return nil, fmt.Errorf("create firestore client: %w", err)
	}
	return &Firestore{client: client}, nil
}

// InitRepositories creates all repository instances from a single Firestore connection.
func (fs *Firestore) InitRepositories() repo.Repositories {
	return repo.Repositories{
		Auth:         NewAuthRepo(fs),
		Registration: NewRegistrationRepo(fs),
		Notification: NewNotificationRepo(fs),
		Cache:        NewCacheRepo(fs),
	}
}

// Ping preforms a lightweight health check to verify Firestore connectivity.
// In firestore, even if the "ping" document doesn't exist, a 'NotFound'
// response proves that we can reach the database server.
func (fs *Firestore) Ping(ctx context.Context) error {
	_, err := fs.client.Collection(collectionHealth).Doc("ping").Get(ctx)

	// If the error is only that the doc is missing, the connection is actually OK.
	if status.Code(err) == codes.NotFound {
		return nil
	}
	return err
}

// Close gracefully shuts down the Firestore client.
func (fs *Firestore) Close() error {
	return fs.client.Close()
}
