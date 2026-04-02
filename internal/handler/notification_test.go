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
			"id-1": {ID: "id-1", URL: "https://example.com", Event: model.EventInvoke},
			"id-2": {ID: "id-2", URL: "https://example.com", Event: model.EventRegister},
			"id-3": {ID: "id-3", URL: "https://example.com", Event: model.EventDelete},
		},
	}
}

func (s *notificationServiceStub) Notify(context.Context, model.Event, string, time.Time)          {}
func (s *notificationServiceStub) CheckThresholds(context.Context, string, model.DashboardFeature) {}

func (s *notificationServiceStub) Create(_ context.Context, n model.Notification) (string, error) {
	if err := n.Validate(); err != nil {
		return "", err
	}
	id := fmt.Sprintf("id-%d", len(s.notifications)+1)
	n.ID = id
	s.notifications[id] = n
	return id, nil
}

func (s *notificationServiceStub) GetByID(_ context.Context, id string) (model.Notification, error) {
	n, ok := s.notifications[id]
	if !ok {
		return model.Notification{}, service.ErrNotificationNotFound
	}
	return n, nil
}

func (s *notificationServiceStub) GetAll(_ context.Context) ([]model.Notification, error) {
	out := make([]model.Notification, 0, len(s.notifications))
	for _, n := range s.notifications {
		out = append(out, n)
	}
	return out, nil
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

func TestNotificationHandler_DeleteMany(t *testing.T) {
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
			wantMessagePart: "unexpected EOF",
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

func TestNotificationHandler_Register(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		wantStatus int
	}{
		{
			name:       "valid notification",
			body:       `{"url":"https://example.com","event":"REGISTER"}`,
			wantStatus: http.StatusCreated,
		},
		{
			name:       "missing fields",
			body:       `{"url":""}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "invalid country",
			body:       `{"url":"https://example.com","country":"123","event":"REGISTER"}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "invalid json",
			body:       `{broken`,
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := newNotificationServiceStub()
			handler := NewNotificationHandler("", stub)

			req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/notifications/", strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("expected status %d, got %d", tt.wantStatus, rec.Code)
			}
		})
	}
}

func TestNotificationHandler_GetByID(t *testing.T) {
	stub := newNotificationServiceStub()
	handler := NewNotificationHandler("", stub)

	t.Run("existing", func(t *testing.T) {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/notifications/id-1/", nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Errorf("expected 200, got %d", rec.Code)
		}
	})

	t.Run("not found", func(t *testing.T) {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/notifications/nonexistent/", nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Errorf("expected 404, got %d", rec.Code)
		}
	})
}

func TestNotificationHandler_GetAll(t *testing.T) {
	stub := newNotificationServiceStub()
	handler := NewNotificationHandler("", stub)

	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/notifications/", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	var notifications []model.Notification
	if err := json.NewDecoder(rec.Body).Decode(&notifications); err != nil {
		t.Fatalf("failed to decode: %v", err)
	}
	if len(notifications) != 3 {
		t.Errorf("expected 3 notifications, got %d", len(notifications))
	}
}

func TestNotificationHandler_Delete(t *testing.T) {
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
