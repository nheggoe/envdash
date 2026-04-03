package firestore

import (
	"context"
	"envdash/internal/model"
	"envdash/internal/repo"
	"errors"
	"fmt"

	"cloud.google.com/go/firestore"
	"google.golang.org/api/iterator"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// RegistrationRepo handles persistence for registration documents.
type RegistrationRepo struct {
	client *firestore.Client
}

// Set updates an existing registration in Firestore within a transaction,
// ensuring the document exists before modification.
func (r *RegistrationRepo) Set(ctx context.Context, id string, reg model.Registration) error {
	return r.client.RunTransaction(ctx, func(ctx context.Context, tx *firestore.Transaction) error {
		docRef := r.client.Collection(collectionRegistrations).Doc(id)

		_, err := tx.Get(docRef)
		if err != nil {
			if status.Code(err) == codes.NotFound {
				return repo.ErrNotFound
			}
			return fmt.Errorf("failed to fetch document in transaction: %w", err)
		}
		reg.ID = id

		return tx.Set(docRef, reg)
	})
}

// NewRegistrationRepo creates a new RegistrationRepo backed by the given Firestore instance.
func NewRegistrationRepo(fs *Firestore) *RegistrationRepo {
	return &RegistrationRepo{client: fs.client}
}

// Create stores a new registration in Firestore.
func (r *RegistrationRepo) Create(ctx context.Context, reg model.Registration) (string, error) {
	// If ID is missing, generate Firestore automatic
	docRef := r.client.Collection(collectionRegistrations).NewDoc()
	reg.ID = docRef.ID
	if _, err := docRef.Set(ctx, reg); err != nil {
		return "", fmt.Errorf("save registration: %w", err)
	}
	return docRef.ID, nil
}

// Get retrieves a registration by its document ID.
func (r *RegistrationRepo) Get(ctx context.Context, id string) (model.Registration, error) {
	doc, err := r.client.Collection(collectionRegistrations).Doc(id).Get(ctx)
	if err != nil {
		if status.Code(err) == codes.NotFound {
			return model.Registration{}, repo.ErrNotFound
		}
		return model.Registration{}, err
	}
	var reg model.Registration
	if err = doc.DataTo(&reg); err != nil {
		return model.Registration{}, fmt.Errorf("failed to decode registration: %w", err)
	}
	return reg, nil
}

// GetAll retrieves all stored configurations.
func (r *RegistrationRepo) GetAll(ctx context.Context) ([]model.Registration, error) {
	iter := r.client.Collection(collectionRegistrations).Documents(ctx)
	defer iter.Stop()

	var results []model.Registration
	for {
		doc, err := iter.Next()
		if errors.Is(err, iterator.Done) {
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

// Update performs a partial update of a registration.
// Only the fields present in the map are modified. The document must exist.
func (r *RegistrationRepo) Update(ctx context.Context, id string, fields map[string]any) error {
	updates := make([]firestore.Update, 0, len(fields))
	for k, v := range fields {
		updates = append(updates, firestore.Update{Path: k, Value: v})
	}

	docRef := r.client.Collection(collectionRegistrations).Doc(id)
	_, err := docRef.Update(ctx, updates)
	if err != nil {
		if status.Code(err) == codes.NotFound {
			return repo.ErrNotFound
		}
		return fmt.Errorf("failed to update registration: %w", err)
	}
	return nil
}

// DeleteMany removes multiple registrations atomically. If any ID does
// not exist, no deletion is committed.
func (r *RegistrationRepo) DeleteMany(ctx context.Context, ids []string) error {
	err := r.client.RunTransaction(ctx, func(ctx context.Context, tx *firestore.Transaction) error {
		docRefs := make([]*firestore.DocumentRef, 0, len(ids))
		for _, id := range ids {
			docRef := r.client.Collection(collectionRegistrations).Doc(id)
			doc, err := tx.Get(docRef)
			if err != nil {
				if status.Code(err) == codes.NotFound {
					return fmt.Errorf("%w %q", repo.ErrNotFound, id)
				}
				return fmt.Errorf("failed to verify registration existence: %w", err)
			}
			if !doc.Exists() {
				return fmt.Errorf("%w %q", repo.ErrNotFound, id)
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
func (r *RegistrationRepo) Delete(ctx context.Context, id string) error {
	docRef := r.client.Collection(collectionRegistrations).Doc(id)
	_, err := docRef.Get(ctx)
	if err != nil {
		if status.Code(err) == codes.NotFound {
			return repo.ErrNotFound
		}
		return fmt.Errorf("failed to verify document existence: %w", err)
	}
	if _, err := docRef.Delete(ctx); err != nil {
		return fmt.Errorf("failed to delete document: %w", err)
	}
	return nil
}
