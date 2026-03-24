package repository

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"cloud.google.com/go/firestore"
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

// FirestoreRepository wraps a Firestore client and exposes a clean,
// domain specific API for storing and retrieving data.
type FirestoreRepository struct {
	client *firestore.Client
}

// NewFirestoreRepository initializes a new Firestore client using the given
// project ID. If the client cannot be created, an error is returned.
func NewFirestoreRepository(ctx context.Context, projectID string) (*FirestoreRepository, error) {
	client, err := firestore.NewClient(ctx, projectID)
	if err != nil {
		return nil, fmt.Errorf("failed to create firestore client: %w", err)
	}
	return &FirestoreRepository{client: client}, nil
}

// Close gracefully shuts down the Firestore client.
func (r *FirestoreRepository) Close() error {
	return r.client.Close()
}

// Ping preforms a lightweight health check to verify Firestore connectivity.
// In firestore, even if the "ping" document doesn't exist, a 'NotFound'
// response proves that we can reach the database server.
func (r *FirestoreRepository) Ping(ctx context.Context) error {
	_, err := r.client.Collection(collectionHealth).Doc("ping").Get(ctx)

	// If the error is only that the doc is missing, the connection is actually OK.
	if status.Code(err) == codes.NotFound {
		return nil
	}
	return err
}

// Status returns an HTTP status code based on the connection to Firestore.
func (r *FirestoreRepository) Status(ctx context.Context) int {
	if err := r.Ping(ctx); err != nil {
		return http.StatusInternalServerError
	}
	return http.StatusOK

}
