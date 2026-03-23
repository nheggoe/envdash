package repository

import (
	"context"
	"envdash/internal/model"
	"fmt"

	"google.golang.org/api/iterator"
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
		if err == iterator.Done {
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
