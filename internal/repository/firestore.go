package repository

import (
	"errors"
	"fmt"
	"time"

	"cloud.google.com/go/firestore"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"context"
	"envdash/internal/model"
)

const (
	collectionRegistrations = "registrations"
	collectionHealth        = "_health"
)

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

// SaveRegistration stores a new registration in Firestore.
func (r *FirestoreRepository) SaveRegistration(ctx context.Context, reg model.Registration) (string, error) {
	reg.LastChange = time.Now().Format("20060102 15:04")
	// If ID is missing, generate Firestore automatic
	docRef := r.client.Collection(collectionRegistrations).NewDoc()
	reg.ID = docRef.ID
	if _, err := docRef.Set(ctx, reg); err != nil {
		return "", fmt.Errorf("save registration: %w", err)
	}
	return docRef.ID, nil
}

// GetRegistration retrieves a registration by its document ID.
func (r *FirestoreRepository) GetRegistration(ctx context.Context, id string) (model.Registration, error) {
	doc, err := r.client.Collection(collectionRegistrations).Doc(id).Get(ctx)
	if err != nil {
		if status.Code(err) == codes.NotFound {
			return model.Registration{}, ErrNotFound
		}
		return model.Registration{}, err
	}
	var reg model.Registration
	if err = doc.DataTo(&reg); err != nil {
		return model.Registration{}, fmt.Errorf("decode error: %w", err)
	}
	return reg, err
}

// Ping preforms a lightweight health check to verify Firestore connectivity.
func (r *FirestoreRepository) Ping(ctx context.Context) error {
	_, err := r.client.Collection(collectionHealth).Doc("ping").Get(ctx)

	if status.Code(err) == codes.NotFound {
		return nil
	}
	return err
}

// Close releases underlying Firestore resources.
func (r *FirestoreRepository) Close() error {
	return r.client.Close()
}
