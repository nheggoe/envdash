package firestore

import (
	"context"
	"envdash/internal/model"
	"envdash/internal/repo"

	"cloud.google.com/go/firestore"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var _ repo.AuthenticationRepo = (*AuthenticationRepo)(nil)

type AuthenticationRepo struct {
	client *firestore.Client
}

func (r *AuthenticationRepo) Exists(ctx context.Context, apiKey string) (bool, error) {
	_, err := r.client.Collection(collectionAuthentication).Doc(apiKey).Get(ctx)
	if status.Code(err) == codes.NotFound {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

func NewAuthRepo(fs *Firestore) *AuthenticationRepo {
	return &AuthenticationRepo{client: fs.client}
}

// Create inserts a new authentication entry into the Firestore collection using the provided API key and context.
func (r *AuthenticationRepo) Create(ctx context.Context, apiKey string, entry model.AuthEntry) error {
	ref := r.client.Collection(collectionAuthentication).Doc(apiKey)
	_, err := ref.Set(ctx, entry)
	return err
}

// Delete removes an authentication entry from the Firestore collection identified by the provided API key.
func (r *AuthenticationRepo) Delete(ctx context.Context, apiKey string) error {
	ref := r.client.Collection(collectionAuthentication).Doc(apiKey)
	_, err := ref.Get(ctx)
	if err != nil {
		if status.Code(err) == codes.NotFound {
			return repo.ErrNotFound
		}
		return err
	}

	_, err = ref.Delete(ctx)
	return err
}
