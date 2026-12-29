package auth

import (
	"context"

	"cloud.google.com/go/firestore"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"envdash/internal/store"
)

const collection = "authentications"

// Repository defines storage operations for API keys.
type Repository interface {
	Create(ctx context.Context, apiKey string, entry Entry) error
	Delete(ctx context.Context, apiKey string) error
	Exists(ctx context.Context, apiKey string) (bool, error)
}

// FirestoreRepository stores API keys in Firestore.
type FirestoreRepository struct {
	client *firestore.Client
}

var _ Repository = (*FirestoreRepository)(nil)

// NewFirestoreRepository uses the shared Firestore client.
func NewFirestoreRepository(client *firestore.Client) *FirestoreRepository {
	return &FirestoreRepository{client: client}
}

func (r *FirestoreRepository) Exists(ctx context.Context, apiKey string) (bool, error) {
	_, err := r.client.Collection(collection).Doc(apiKey).Get(ctx)
	if status.Code(err) == codes.NotFound {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

// Create inserts a new authentication entry into the Firestore collection using the provided API key and context.
func (r *FirestoreRepository) Create(ctx context.Context, apiKey string, entry Entry) error {
	ref := r.client.Collection(collection).Doc(apiKey)
	_, err := ref.Set(ctx, entry)
	return err
}

// Delete removes an authentication entry from the Firestore collection identified by the provided API key.
func (r *FirestoreRepository) Delete(ctx context.Context, apiKey string) error {
	ref := r.client.Collection(collection).Doc(apiKey)
	_, err := ref.Get(ctx)
	if err != nil {
		if status.Code(err) == codes.NotFound {
			return store.ErrNotFound
		}
		return err
	}

	_, err = ref.Delete(ctx)
	return err
}
