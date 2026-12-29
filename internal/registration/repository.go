package registration

import (
	"context"
	"errors"
	"fmt"

	"cloud.google.com/go/firestore"
	"google.golang.org/api/iterator"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"envdash/internal/store"
)

const collection = "registrations"

// Repository defines the persistence contract for registrations.
type Repository interface {
	Create(ctx context.Context, reg Registration) (string, error)
	Get(ctx context.Context, id string) (Registration, error)
	GetAll(ctx context.Context) ([]Registration, error)
	Set(ctx context.Context, id string, reg Registration) error
	Update(ctx context.Context, id string, fields map[string]any) error
	Delete(ctx context.Context, id string) error
	DeleteMany(ctx context.Context, ids []string) error
}

// FirestoreRepository handles persistence for registration documents.
type FirestoreRepository struct {
	client *firestore.Client
}

var _ Repository = (*FirestoreRepository)(nil)

// NewFirestoreRepository uses the shared Firestore client.
func NewFirestoreRepository(client *firestore.Client) *FirestoreRepository {
	return &FirestoreRepository{client: client}
}

// Set updates an existing registration in Firestore within a transaction,
// ensuring the document exists before modification.
func (r *FirestoreRepository) Set(ctx context.Context, id string, reg Registration) error {
	return r.client.RunTransaction(ctx, func(ctx context.Context, tx *firestore.Transaction) error {
		docRef := r.client.Collection(collection).Doc(id)

		_, err := tx.Get(docRef)
		if err != nil {
			if status.Code(err) == codes.NotFound {
				return store.ErrNotFound
			}
			return fmt.Errorf("failed to fetch document in transaction: %w", err)
		}
		reg.ID = id

		return tx.Set(docRef, reg)
	})
}

// Create stores a new registration in Firestore.
func (r *FirestoreRepository) Create(ctx context.Context, reg Registration) (string, error) {
	// If ID is missing, generate Firestore automatic
	docRef := r.client.Collection(collection).NewDoc()
	reg.ID = docRef.ID
	if _, err := docRef.Set(ctx, reg); err != nil {
		return "", fmt.Errorf("save registration: %w", err)
	}
	return docRef.ID, nil
}

// Get retrieves a registration by its document ID.
func (r *FirestoreRepository) Get(ctx context.Context, id string) (Registration, error) {
	doc, err := r.client.Collection(collection).Doc(id).Get(ctx)
	if err != nil {
		if status.Code(err) == codes.NotFound {
			return Registration{}, store.ErrNotFound
		}
		return Registration{}, err
	}
	var reg Registration
	if err = doc.DataTo(&reg); err != nil {
		return Registration{}, fmt.Errorf("failed to decode registration: %w", err)
	}
	return reg, nil
}

// GetAll retrieves all stored configurations.
func (r *FirestoreRepository) GetAll(ctx context.Context) ([]Registration, error) {
	iter := r.client.Collection(collection).Documents(ctx)
	defer iter.Stop()

	var results []Registration
	for {
		doc, err := iter.Next()
		if errors.Is(err, iterator.Done) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("failed to iterate registrations: %w", err)
		}

		var reg Registration
		if err = doc.DataTo(&reg); err != nil {
			return nil, fmt.Errorf("failed to decode: %w", err)
		}
		results = append(results, reg)
	}

	return results, nil
}

// Update performs a partial update of a registration.
// Only the fields present in the map are modified. The document must exist.
func (r *FirestoreRepository) Update(ctx context.Context, id string, fields map[string]any) error {
	updates := make([]firestore.Update, 0, len(fields))
	for k, v := range fields {
		updates = append(updates, firestore.Update{Path: k, Value: v})
	}

	docRef := r.client.Collection(collection).Doc(id)
	_, err := docRef.Update(ctx, updates)
	if err != nil {
		if status.Code(err) == codes.NotFound {
			return store.ErrNotFound
		}
		return fmt.Errorf("failed to update registration: %w", err)
	}
	return nil
}

// DeleteMany removes multiple registrations atomically. If any ID does
// not exist, no deletion is committed.
func (r *FirestoreRepository) DeleteMany(ctx context.Context, ids []string) error {
	err := r.client.RunTransaction(ctx, func(ctx context.Context, tx *firestore.Transaction) error {
		docRefs := make([]*firestore.DocumentRef, 0, len(ids))
		for _, id := range ids {
			docRef := r.client.Collection(collection).Doc(id)
			doc, err := tx.Get(docRef)
			if err != nil {
				if status.Code(err) == codes.NotFound {
					return fmt.Errorf("%w %q", store.ErrNotFound, id)
				}
				return fmt.Errorf("failed to verify registration existence: %w", err)
			}
			if !doc.Exists() {
				return fmt.Errorf("%w %q", store.ErrNotFound, id)
			}
			docRefs = append(docRefs, docRef)
		}

		for _, docRef := range docRefs {
			if err := tx.Delete(docRef); err != nil {
				return fmt.Errorf("failed to stage registration delete: %w", err)
			}
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("failed to delete registrations in transaction: %w", err)
	}
	return nil
}

// Delete removes a registration but verifies its existence first
// to allow the API to return a 404 error if the ID is invalid.
func (r *FirestoreRepository) Delete(ctx context.Context, id string) error {
	docRef := r.client.Collection(collection).Doc(id)
	_, err := docRef.Get(ctx)
	if err != nil {
		if status.Code(err) == codes.NotFound {
			return store.ErrNotFound
		}
		return fmt.Errorf("failed to verify document existence: %w", err)
	}
	if _, err := docRef.Delete(ctx); err != nil {
		return fmt.Errorf("failed to delete document: %w", err)
	}
	return nil
}
