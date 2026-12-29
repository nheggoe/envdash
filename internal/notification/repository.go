package notification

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

const collection = "notifications"

// Repository defines the persistence contract for notifications.
type Repository interface {
	Create(ctx context.Context, notification Notification) (string, error)
	Get(ctx context.Context, id string) (Notification, error)
	GetAll(ctx context.Context) ([]Notification, error)
	GetByEvent(ctx context.Context, event Event) ([]Notification, error)
	Delete(ctx context.Context, id string) error
	DeleteMany(ctx context.Context, ids []string) error
	CountWebhooks(ctx context.Context) (int, error)
}

// FirestoreRepository handles persistence for notification documents.
type FirestoreRepository struct {
	client *firestore.Client
}

var _ Repository = (*FirestoreRepository)(nil)

// NewFirestoreRepository uses the shared Firestore client.
func NewFirestoreRepository(client *firestore.Client) *FirestoreRepository {
	return &FirestoreRepository{client: client}
}

// Create registers a new webhook for event notifications.
func (r *FirestoreRepository) Create(ctx context.Context, notification Notification) (string, error) {
	docRef := r.client.Collection(collection).NewDoc()
	notification.ID = docRef.ID

	if _, err := docRef.Set(ctx, notification); err != nil {
		return "", fmt.Errorf("failed to save notification: %w", err)
	}
	return notification.ID, nil
}

// Get retrieves a single notification by its document ID.
func (r *FirestoreRepository) Get(ctx context.Context, id string) (Notification, error) {
	doc, err := r.client.Collection(collection).Doc(id).Get(ctx)
	if err != nil {
		if status.Code(err) == codes.NotFound {
			return Notification{}, store.ErrNotFound
		}
		return Notification{}, fmt.Errorf("failed to get notification: %w", err)
	}
	var notification Notification
	if err := doc.DataTo(&notification); err != nil {
		return Notification{}, fmt.Errorf("failed to decode notification: %w", err)
	}
	return notification, nil
}

// GetAll retrieves all registered notifications.
func (r *FirestoreRepository) GetAll(ctx context.Context) ([]Notification, error) {
	iter := r.client.Collection(collection).Documents(ctx)
	defer iter.Stop()

	var results []Notification
	for {
		doc, err := iter.Next()
		if errors.Is(err, iterator.Done) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("failed to iterate notifications: %w", err)
		}
		var notification Notification
		if err := doc.DataTo(&notification); err != nil {
			return nil, fmt.Errorf("failed to decode notification: %w", err)
		}
		results = append(results, notification)
	}
	return results, nil
}

// GetByEvent retrieves all webhooks subscribed to a specific event type.
func (r *FirestoreRepository) GetByEvent(ctx context.Context, event Event) ([]Notification, error) {
	iter := r.client.Collection(collection).Where("event", "==", event).Documents(ctx)
	defer iter.Stop()
	var notes []Notification
	for {
		doc, err := iter.Next()
		if errors.Is(err, iterator.Done) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("failed to fetch notifications: %w", err)
		}
		var notification Notification
		if err := doc.DataTo(&notification); err != nil {
			return nil, fmt.Errorf("failed to decode notification: %w", err)
		}
		notes = append(notes, notification)
	}
	return notes, nil
}

// Delete removes a webhook registration.
func (r *FirestoreRepository) Delete(ctx context.Context, id string) error {
	docRef := r.client.Collection(collection).Doc(id)
	_, err := docRef.Get(ctx)
	if err != nil {
		if status.Code(err) == codes.NotFound {
			return store.ErrNotFound
		}
		return fmt.Errorf("failed to verify notification existence: %w", err)
	}
	if _, err := docRef.Delete(ctx); err != nil {
		return fmt.Errorf("failed to delete notification: %w", err)
	}
	return nil
}

// DeleteMany removes multiple webhook registrations atomically. If any ID does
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
				return fmt.Errorf("failed to verify notification existence: %w", err)
			}
			if !doc.Exists() {
				return fmt.Errorf("%w %q", store.ErrNotFound, id)
			}
			docRefs = append(docRefs, docRef)
		}

		for _, docRef := range docRefs {
			if err := tx.Delete(docRef); err != nil {
				return fmt.Errorf("failed to stage notification delete: %w", err)
			}
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("failed to delete notifications in transaction: %w", err)
	}
	return nil
}

// CountWebhooks returns the total number of registered webhooks.
func (r *FirestoreRepository) CountWebhooks(ctx context.Context) (int, error) {
	iter := r.client.Collection(collection).Documents(ctx)
	defer iter.Stop()

	count := 0
	for {
		_, err := iter.Next()
		if errors.Is(err, iterator.Done) {
			break
		}
		if err != nil {
			return 0, fmt.Errorf("failed to count webhooks: %w", err)
		}
		count++
	}
	return count, nil
}
