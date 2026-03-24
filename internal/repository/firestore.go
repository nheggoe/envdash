package repository

import (
	"context"
	"envdash/internal/config"
	"errors"
	"log"
	"net/http"

	"cloud.google.com/go/firestore"
	"google.golang.org/api/option"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Collection names used in Firestore to ensure consistency across the repository.
const (
	collectionRegistrations = "registrations"
	collectionNotifications = "notifications"
	collectionCache         = "cache"
	collectionHealth        = "_health"
)

// ErrNotFound is a sentinel error used to signal that a requested document does not exist.
var ErrNotFound = errors.New("document not found")

// Firestore wraps a Firestore client and manages its lifecycle.
type Firestore struct {
	client *firestore.Client
}

// MustFirestore initializes a new Firestore client using the given
// config. Panics if the client cannot be created.
func MustFirestore(ctx context.Context, cfg config.DatabaseConfig) *Firestore {
	option.WithAuthCredentialsFile(option.ServiceAccount, "service-account-file.json")
	client, err := firestore.NewClient(ctx, cfg.FirebaseProjectID)
	if err != nil {
		log.Fatalf("failed to create firestore client: %v", err)
	}
	return &Firestore{client: client}
}

// Close gracefully shuts down the Firestore client.
func (f *Firestore) Close() error {
	return f.client.Close()
}

// Ping preforms a lightweight health check to verify Firestore connectivity.
// In firestore, even if the "ping" document doesn't exist, a 'NotFound'
// response proves that we can reach the database server.
func (f *Firestore) Ping(ctx context.Context) error {
	_, err := f.client.Collection(collectionHealth).Doc("ping").Get(ctx)

	// If the error is only that the doc is missing, the connection is actually OK.
	if status.Code(err) == codes.NotFound {
		return nil
	}
	return err
}

// Status returns an HTTP status code based on the connection to Firestore.
func (f *Firestore) Status(ctx context.Context) int {
	if err := f.Ping(ctx); err != nil {
		return http.StatusInternalServerError
	}
	return http.StatusOK
}
