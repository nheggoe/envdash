package handler

import (
	"context"
	"encoding/json"
	"envdash/internal/model"
	"envdash/internal/service"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"
)

// ==================== stub ====================

type notificationServiceStub struct {
	notifications map[string]model.Notification
}

func newNotificationServiceStub() *notificationServiceStub {
	return &notificationServiceStub{
		notifications: map[string]model.Notification{
			"id-1": {ID: "id-1"},
			"id-2": {ID: "id-2"},
			"id-3": {ID: "id-3"},
		},
	}
}

func (s *notificationServiceStub) Notify(context.Context, model.Event, string, time.Time) {}

func (s *notificationServiceStub) Create(context.Context, model.Notification) (string, error) {
	return "", nil
}

func (s *notificationServiceStub) GetByID(context.Context, string) (model.Notification, error) {
	return model.Notification{}, nil
}

func (s *notificationServiceStub) GetAll(context.Context) ([]model.Notification, error) {
	return nil, nil
}

func (s *notificationServiceStub) Delete(_ context.Context, id string) error {
	if _, ok := s.notifications[id]; !ok {
		return service.ErrNotificationNotFound
	}
	delete(s.notifications, id)
	return nil
}

func (s *notificationServiceStub) DeleteMany(_ context.Context, ids []string) error {
	for _, id := range ids {
		if _, ok := s.notifications[id]; !ok {
			return fmt.Errorf("%w %q", service.ErrNotificationNotFound, id)
		}
	}
	for _, id := range ids {
		delete(s.notifications, id)
	}
	return nil
}

func (s *notificationServiceStub) CountWebhooks(context.Context) (int, error) {
	return 0, nil
}

var _ service.NotificationService = (*notificationServiceStub)(nil) // compiler interface satisfaction check

// ==================== tests ====================

func TestBatchDeleteNotifications(t *testing.T) {
	tests := []struct {
		name            string
		body            string
		wantStatus      int
		wantMessagePart string
		remainingIDs    []string
	}{
		{
			name:         "success",
			body:         `{"ids":["id-1","id-2"]}`,
			wantStatus:   http.StatusNoContent,
			remainingIDs: []string{"id-3"},
		},
		{
			name:            "invalid json",
			body:            `{`,
			wantStatus:      http.StatusBadRequest,
			wantMessagePart: "invalid JSON body",
			remainingIDs:    []string{"id-1", "id-2", "id-3"},
		},
		{
			name:            "empty ids",
			body:            `{"ids":[]}`,
			wantStatus:      http.StatusBadRequest,
			wantMessagePart: "ids must not be empty",
			remainingIDs:    []string{"id-1", "id-2", "id-3"},
		},
		{
			name:            "contains empty id",
			body:            `{"ids":["id-1",""]}`,
			wantStatus:      http.StatusBadRequest,
			wantMessagePart: "ids must not contain empty values",
			remainingIDs:    []string{"id-1", "id-2", "id-3"},
		},
		{
			name:            "missing id",
			body:            `{"ids":["id-1","missing"]}`,
			wantStatus:      http.StatusNotFound,
			wantMessagePart: "notification not found",
			remainingIDs:    []string{"id-1", "id-2", "id-3"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := newNotificationServiceStub()
			handler := NewNotificationHandler("", stub)

			req := httptest.NewRequestWithContext(
				t.Context(),
				http.MethodDelete,
				"/notifications/",
				strings.NewReader(tt.body),
			)
			req.Header.Set("Content-Type", "application/json")

			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf("expected status %d, got %d", tt.wantStatus, rec.Code)
			}

			if tt.wantMessagePart != "" {
				var apiErr struct {
					Message string `json:"message"`
				}
				if err := json.NewDecoder(rec.Body).Decode(&apiErr); err != nil {
					t.Fatalf("failed to decode error response: %v", err)
				}
				if !strings.Contains(apiErr.Message, tt.wantMessagePart) {
					t.Fatalf("expected message to contain %q, got %q", tt.wantMessagePart, apiErr.Message)
				}
			}

			for _, id := range tt.remainingIDs {
				if _, ok := stub.notifications[id]; !ok {
					t.Fatalf("expected id %s to remain", id)
				}
			}
			for id := range stub.notifications {
				if !slices.Contains(tt.remainingIDs, id) {
					t.Fatalf("unexpected remaining id %s", id)
				}
			}
		})
	}
}

func TestDeleteNotificationByID(t *testing.T) {
	stub := newNotificationServiceStub()
	handler := NewNotificationHandler("", stub)

	req := httptest.NewRequestWithContext(t.Context(), http.MethodDelete, "/notifications/id-1/", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("expected status %d, got %d", http.StatusNoContent, rec.Code)
	}

	if _, ok := stub.notifications["id-1"]; ok {
		t.Fatal("expected id-1 to be deleted")
	}
}
