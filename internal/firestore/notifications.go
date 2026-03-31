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

// NotificationRepo handles persistence for notification documents.
type NotificationRepo struct {
	client *firestore.Client
}

// NewNotificationRepo creates a new NotificationRepo backed by the given Firestore instance.
func NewNotificationRepo(fs *Firestore) *NotificationRepo {
	return &NotificationRepo{client: fs.client}
}

// Create registers a new webhook for event notifications.
func (r *NotificationRepo) Create(ctx context.Context, notification model.Notification) (string, error) {
	docRef := r.client.Collection(collectionNotifications).NewDoc()
	notification.ID = docRef.ID

	if _, err := docRef.Set(ctx, notification); err != nil {
		return "", fmt.Errorf("failed to save notification: %w", err)
	}
	return notification.ID, nil
}

// Get retrieves a single notification by its document ID.
func (r *NotificationRepo) Get(ctx context.Context, id string) (model.Notification, error) {
	doc, err := r.client.Collection(collectionNotifications).Doc(id).Get(ctx)
	if err != nil {
		if status.Code(err) == codes.NotFound {
			return model.Notification{}, repo.ErrNotFound
		}
		return model.Notification{}, fmt.Errorf("failed to get notification: %w", err)
	}
	var notification model.Notification
	if err := doc.DataTo(&notification); err != nil {
		return model.Notification{}, fmt.Errorf("failed to decode notification: %w", err)
	}
	return notification, nil
}

// GetAll retrieves all registered notifications.
func (r *NotificationRepo) GetAll(ctx context.Context) ([]model.Notification, error) {
	iter := r.client.Collection(collectionNotifications).Documents(ctx)
	defer iter.Stop()

	var results []model.Notification
	for {
		doc, err := iter.Next()
		if errors.Is(err, iterator.Done) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("failed to iterate notifications: %w", err)
		}
		var notification model.Notification
		if err := doc.DataTo(&notification); err != nil {
			return nil, fmt.Errorf("failed to decode notification: %w", err)
		}
		results = append(results, notification)
	}
	if results == nil {
		return []model.Notification{}, nil
	}
	return results, nil
}

// GetByEvent retrieves all webhooks subscribed to a specific event type.
func (r *NotificationRepo) GetByEvent(ctx context.Context, event model.Event) ([]model.Notification, error) {
	iter := r.client.Collection(collectionNotifications).Where("event", "==", event).Documents(ctx)
	defer iter.Stop()
	var notes []model.Notification
	for {
		doc, err := iter.Next()
		if errors.Is(err, iterator.Done) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("failed to fetch notifications: %w", err)
		}
		var notification model.Notification
		if err := doc.DataTo(&notification); err != nil {
			return nil, fmt.Errorf("failed to decode notification: %w", err)
		}
		notes = append(notes, notification)
	}
	return notes, nil
}

// Delete removes a webhook registration.
func (r *NotificationRepo) Delete(ctx context.Context, id string) error {
	docRef := r.client.Collection(collectionNotifications).Doc(id)
	_, err := docRef.Get(ctx)
	if err != nil {
		if status.Code(err) == codes.NotFound {
			return repo.ErrNotFound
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
func (r *NotificationRepo) DeleteMany(ctx context.Context, ids []string) error {
	err := r.client.RunTransaction(ctx, func(ctx context.Context, tx *firestore.Transaction) error {
		docRefs := make([]*firestore.DocumentRef, 0, len(ids))
		for _, id := range ids {
			docRef := r.client.Collection(collectionNotifications).Doc(id)
			doc, err := tx.Get(docRef)
			if err != nil {
				if status.Code(err) == codes.NotFound {
					return fmt.Errorf("%w %q", repo.ErrNotFound, id)
				}
				return fmt.Errorf("failed to verify notification existence: %w", err)
			}
			if !doc.Exists() {
				return fmt.Errorf("%w %q", repo.ErrNotFound, id)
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
func (r *NotificationRepo) CountWebhooks(ctx context.Context) (int, error) {
	iter := r.client.Collection(collectionNotifications).Documents(ctx)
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
