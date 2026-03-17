package repository

import (
	"cloud.google.com/go/firestore"
	"context"
	"envdash/internal/model"
)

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
		return nil, err
	}
	return &FirestoreRepository{client: client}, nil
}

// SaveRegistration stores a new registration in Firestore.
func (r *FirestoreRepository) SaveRegistration(ctx context.Context, reg model.Registration) (string, error) {
	// If ID is missing, generate Firestore automatic
	docRef := r.client.Collection("registrations").NewDoc()
	reg.ID = docRef.ID
	_, err := docRef.Set(ctx, reg)
	return docRef.ID, err
}

// GetRegistration retrieves a registration by its document ID.
func (r *FirestoreRepository) GetRegistration(ctx context.Context, id string) (model.Registration, error) {
	doc, err := r.client.Collection("registrations").Doc(id).Get(ctx)
	if err != nil {
		return model.Registration{}, err
	}
	var reg model.Registration
	err = doc.DataTo(&reg)
	return reg, err
}

// Status preforms a lightweight health check to verify Firestore connectivity.
func (r *FirestoreRepository) Status(ctx context.Context) error {
	_, err := r.client.Collection("registrations").Limit(1).Documents(ctx).GetAll()
	return err
}

// Close releases underlying Firestore resources.
func (r *FirestoreRepository) Close() error {
	return r.client.Close()
}
