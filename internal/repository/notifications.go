package repository

import (
	"context"
	"envdash/internal/model"
	"errors"
	"fmt"

	"google.golang.org/api/iterator"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// SaveNotification registers a new webhook for event notifications.
func (r *FirestoreRepository) SaveNotification(ctx context.Context, notification model.Notification) (string, error) {
	docRef := r.client.Collection(collectionNotifications).NewDoc()
	notification.ID = docRef.ID

	if _, err := docRef.Set(ctx, notification); err != nil {
		return "", fmt.Errorf("failed to save notification: %w", err)
	}
	return notification.ID, nil
}

// GetNotificationByEvent retrieves all webhooks subscribed to a specific event type.
func (r *FirestoreRepository) GetNotificationByEvent(ctx context.Context, event string) ([]model.Notification, error) {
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

// DeleteNotification removes a webhook registration.
func (r *FirestoreRepository) DeleteNotification(ctx context.Context, id string) error {
	docRef := r.client.Collection(collectionNotifications).Doc(id)
	_, err := docRef.Delete(ctx)
	if err != nil {
		if status.Code(err) == codes.NotFound {
			return ErrNotFound
		}
		return fmt.Errorf("failed to verify notification existence: %w", err)
	}
	if _, err := docRef.Delete(ctx); err != nil {
		return fmt.Errorf("failed to delete notification: %w", err)
	}
	return nil
}

// CountWebhooks returns the total number of registered webhooks.
func (r *FirestoreRepository) CountWebhooks(ctx context.Context) (int, error) {
	// Iterate through the collection to count documents.
	iter := r.client.Collection(collectionNotifications).Documents(ctx)
	defer iter.Stop()

	count := 0
	for {
		_, err := iter.Next()
		if errors.Is(err, iterator.Done) {
			break
		}
		if err != nil {
			return 0, fmt.Errorf("failed to count webhooks : %w", err)
		}
		count++
	}
	return count, nil
}
