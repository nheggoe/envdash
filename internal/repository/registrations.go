package repository

import (
	"context"
	"envdash/internal/model"
	"fmt"
	"time"

	"cloud.google.com/go/firestore"
	"google.golang.org/api/iterator"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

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
		return model.Registration{}, fmt.Errorf("failed to decode registration: %w", err)
	}
	return reg, err
}

// GetAllRegistrations retrieves all stored configurations.
func (r *FirestoreRepository) GetAllRegistrations(ctx context.Context) ([]model.Registration, error) {
	iter := r.client.Collection(collectionRegistrations).Documents(ctx)
	defer iter.Stop()

	var results []model.Registration
	for {
		doc, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("failed to iterate registrations: %w", err)
		}

		var reg model.Registration
		if err = doc.DataTo(&reg); err != nil {
			return nil, fmt.Errorf("failed to decode: %w", err)
		}
		results = append(results, reg)
	}

	// Returns an empty list instead of nil if no document exists.
	if results == nil {
		return []model.Registration{}, nil
	}
	return results, nil
}

// UpdateRegistration preforms an atomic update of a registration.
// It uses a transaction to ensure the document exists before overwriting.
func (r *FirestoreRepository) UpdateRegistration(ctx context.Context, id string, reg model.Registration) error {
	return r.client.RunTransaction(ctx, func(ctx context.Context, tx *firestore.Transaction) error {
		docRef := r.client.Collection(collectionRegistrations).Doc(id)

		_, err := tx.Get(docRef)
		if err != nil {
			if status.Code(err) == codes.NotFound {
				return ErrNotFound
			}
			return fmt.Errorf("failed to fetch document in transaction: %w", err)
		}
		reg.ID = id
		reg.LastChange = time.Now().UTC().Format("20060102 15:04")

		return tx.Set(docRef, reg)
	})
}

// DeleteRegistration removes a registration but verifies its existence first
// to allow the API to return a 404 error if the ID is invalid.
func (r *FirestoreRepository) DeleteRegistration(ctx context.Context, id string) error {
	docRef := r.client.Collection(collectionRegistrations).Doc(id)
	_, err := docRef.Get(ctx)
	if err != nil {
		if status.Code(err) == codes.NotFound {
			return ErrNotFound
		}
		return fmt.Errorf("failed to verify document existence: %w", err)
	}
	if _, err := docRef.Delete(ctx); err != nil {
		return fmt.Errorf("failed to delete document: %w", err)
	}
	return nil
}
