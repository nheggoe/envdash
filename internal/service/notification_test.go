package service

import (
	"context"
	"encoding/json"
	"envdash/internal/model"
	"envdash/internal/repo"
	"envdash/internal/util"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

// ==================== stub ====================

type inMemoryNotificationRepo struct {
	data map[string]model.Notification
}

func newInMemoryNotificationRepo(notifications ...model.Notification) *inMemoryNotificationRepo {
	data := make(map[string]model.Notification)
	for _, n := range notifications {
		data[n.ID] = n
	}
	return &inMemoryNotificationRepo{data: data}
}

func (r *inMemoryNotificationRepo) Create(_ context.Context, n model.Notification) (string, error) {
	id, err := generateTestID()
	if err != nil {
		return "", err
	}
	n.ID = id
	r.data[id] = n
	return id, nil
}

func (r *inMemoryNotificationRepo) Get(_ context.Context, id string) (model.Notification, error) {
	n, ok := r.data[id]
	if !ok {
		return model.Notification{}, repo.ErrNotFound
	}
	return n, nil
}

func (r *inMemoryNotificationRepo) GetAll(_ context.Context) ([]model.Notification, error) {
	out := make([]model.Notification, 0, len(r.data))
	for _, n := range r.data {
		out = append(out, n)
	}
	return out, nil
}

func (r *inMemoryNotificationRepo) GetByEvent(_ context.Context, event model.Event) ([]model.Notification, error) {
	var out []model.Notification
	for _, n := range r.data {
		if n.Event == event {
			out = append(out, n)
		}
	}
	return out, nil
}

func (r *inMemoryNotificationRepo) Delete(_ context.Context, id string) error {
	if _, ok := r.data[id]; !ok {
		return repo.ErrNotFound
	}
	delete(r.data, id)
	return nil
}

func (r *inMemoryNotificationRepo) DeleteMany(_ context.Context, ids []string) error {
	for _, id := range ids {
		if _, ok := r.data[id]; !ok {
			return repo.ErrNotFound
		}
	}
	for _, id := range ids {
		delete(r.data, id)
	}
	return nil
}

func (r *inMemoryNotificationRepo) CountWebhooks(_ context.Context) (int, error) {
	return len(r.data), nil
}

var _ repo.NotificationRepo = (*inMemoryNotificationRepo)(nil) // compiler interface satisfaction check

// ==================== tests ====================

func TestNotificationService_Notify(t *testing.T) {
	t.Run("matching subscriber", func(t *testing.T) {
		var got webhookPayload
		done := make(chan struct{})
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			close(done)
		}))
		defer srv.Close()

		ts := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
		inMemoryNotifRepo := newInMemoryNotificationRepo(model.Notification{
			ID: "n-1", URL: srv.URL, Event: model.EventRegister, CountryISOCode: "NO",
		})
		svc := NewNotificationService(inMemoryNotifRepo)

		svc.Notify(t.Context(), model.EventRegister, "NO", ts)

		select {
		case <-done:
		case <-time.After(3 * time.Second):
			t.Fatal("timed out waiting for webhook")
		}

		if got.ID != "n-1" {
			t.Errorf("expected ID %q, got %q", "n-1", got.ID)
		}
		if got.Event != model.EventRegister {
			t.Errorf("expected event %q, got %q", model.EventRegister, got.Event)
		}
		if got.Country != "NO" {
			t.Errorf("expected country %q, got %q", "NO", got.Country)
		}
		if got.Time != util.FormatTime(ts) {
			t.Errorf("expected time %q, got %q", util.FormatTime(ts), got.Time)
		}
	})

	t.Run("empty country matches all", func(t *testing.T) {
		var got webhookPayload
		done := make(chan struct{})
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			close(done)
		}))
		defer srv.Close()

		inMemoryRepo := newInMemoryNotificationRepo(model.Notification{
			ID: "n-1", URL: srv.URL, Event: model.EventRegister, CountryISOCode: "",
		})
		svc := NewNotificationService(inMemoryRepo)

		svc.Notify(t.Context(), model.EventRegister, "SE", time.Now())

		select {
		case <-done:
		case <-time.After(3 * time.Second):
			t.Fatal("timed out: subscriber with empty country should match any event")
		}

		if got.ID != "n-1" {
			t.Errorf("expected ID %q, got %q", "n-1", got.ID)
		}
		if got.Country != "SE" {
			t.Errorf("expected payload country %q, got %q", "SE", got.Country)
		}
	})

	t.Run("country mismatch skipped", func(t *testing.T) {
		called := make(chan struct{}, 1)
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			called <- struct{}{}
		}))
		defer srv.Close()

		inMemRepo := newInMemoryNotificationRepo(model.Notification{
			ID: "n-1", URL: srv.URL, Event: model.EventRegister, CountryISOCode: "SE",
		})
		svc := NewNotificationService(inMemRepo)

		svc.Notify(t.Context(), model.EventRegister, "NO", time.Now())

		select {
		case <-called:
			t.Fatal("subscriber with non-matching country should not be called")
		case <-time.After(200 * time.Millisecond):
			// expected: no call received
		}
	})

	t.Run("event mismatch skipped", func(t *testing.T) {
		called := make(chan struct{}, 1)
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			called <- struct{}{}
		}))
		defer srv.Close()

		inMemRepo := newInMemoryNotificationRepo(model.Notification{
			ID: "n-1", URL: srv.URL, Event: model.EventDelete, CountryISOCode: "NO",
		})
		svc := NewNotificationService(inMemRepo)

		svc.Notify(t.Context(), model.EventRegister, "NO", time.Now())

		select {
		case <-called:
			t.Fatal("subscriber registered for DELETE should not be called on REGISTER")
		case <-time.After(200 * time.Millisecond):
			// expected: no call received
		}
	})

	t.Run("multiple subscribers", func(t *testing.T) {
		var mu sync.Mutex
		received := make(map[string]bool)
		done := make(chan struct{})

		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var p webhookPayload
			if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			mu.Lock()
			received[p.ID] = true
			if len(received) == 2 {
				close(done)
			}
			mu.Unlock()
		}))
		defer srv.Close()

		inMemRepo := newInMemoryNotificationRepo(
			model.Notification{ID: "n-1", URL: srv.URL, Event: model.EventChange, CountryISOCode: "NO"},
			model.Notification{ID: "n-2", URL: srv.URL, Event: model.EventChange, CountryISOCode: ""},
			model.Notification{ID: "n-3", URL: srv.URL, Event: model.EventChange, CountryISOCode: "SE"},
		)
		svc := NewNotificationService(inMemRepo)

		svc.Notify(t.Context(), model.EventChange, "NO", time.Now())

		select {
		case <-done:
		case <-time.After(3 * time.Second):
			t.Fatal("timed out waiting for both webhooks")
		}

		mu.Lock()
		defer mu.Unlock()
		if !received["n-1"] {
			t.Error("expected n-1 (matching country) to be called")
		}
		if !received["n-2"] {
			t.Error("expected n-2 (empty country) to be called")
		}
		if received["n-3"] {
			t.Error("expected n-3 (country SE) to NOT be called")
		}
	})
}

func TestNotificationService_Create(t *testing.T) {
	t.Run("valid notification", func(t *testing.T) {
		svc := NewNotificationService(newInMemoryNotificationRepo())
		id, err := svc.Create(t.Context(), model.Notification{
			URL: "https://example.com", Event: model.EventRegister,
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if id == "" {
			t.Error("expected non-empty ID")
		}
	})

	t.Run("incomplete notification", func(t *testing.T) {
		svc := NewNotificationService(newInMemoryNotificationRepo())
		_, err := svc.Create(t.Context(), model.Notification{})
		if err == nil {
			t.Fatal("expected error, got nil")
		}
		if _, ok := errors.AsType[*model.ErrInvalidNotification](err); !ok {
			t.Errorf("expected *model.ErrInvalidNotification, got %T: %v", err, err)
		}
	})

	t.Run("invalid notification", func(t *testing.T) {
		svc := NewNotificationService(newInMemoryNotificationRepo())
		_, err := svc.Create(t.Context(), model.Notification{
			URL: "https://example.com", Event: model.EventRegister, CountryISOCode: "INVALID",
		})
		if err == nil {
			t.Fatal("expected error, got nil")
		}
		if _, ok := errors.AsType[*model.ErrInvalidNotification](err); !ok {
			t.Errorf("expected *model.ErrInvalidNotification, got %T: %v", err, err)
		}
	})
}

func TestNotificationService_GetByID(t *testing.T) {
	t.Run("existing", func(t *testing.T) {
		inMemRepo := newInMemoryNotificationRepo(model.Notification{
			ID: "n-1", URL: "https://example.com", Event: model.EventRegister,
		})
		svc := NewNotificationService(inMemRepo)

		n, err := svc.GetByID(t.Context(), "n-1")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if n.ID != "n-1" {
			t.Errorf("expected ID %q, got %q", "n-1", n.ID)
		}
	})

	t.Run("not found", func(t *testing.T) {
		svc := NewNotificationService(newInMemoryNotificationRepo())
		_, err := svc.GetByID(t.Context(), "nonexistent")
		if !errors.Is(err, ErrNotificationNotFound) {
			t.Errorf("expected ErrNotificationNotFound, got %v", err)
		}
	})
}

func TestNotificationService_GetAll(t *testing.T) {
	inMemRepo := newInMemoryNotificationRepo(
		model.Notification{ID: "n-1", URL: "https://a.com", Event: model.EventRegister},
		model.Notification{ID: "n-2", URL: "https://b.com", Event: model.EventChange},
	)
	svc := NewNotificationService(inMemRepo)

	all, err := svc.GetAll(t.Context())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(all) != 2 {
		t.Errorf("expected 2 notifications, got %d", len(all))
	}
}

func TestNotificationService_Delete(t *testing.T) {
	t.Run("existing", func(t *testing.T) {
		inMemRepo := newInMemoryNotificationRepo(model.Notification{ID: "n-1"})
		svc := NewNotificationService(inMemRepo)

		if err := svc.Delete(t.Context(), "n-1"); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("not found", func(t *testing.T) {
		svc := NewNotificationService(newInMemoryNotificationRepo())
		err := svc.Delete(t.Context(), "nonexistent")
		if !errors.Is(err, ErrNotificationNotFound) {
			t.Errorf("expected ErrNotificationNotFound, got %v", err)
		}
	})
}

func TestNotificationService_DeleteMany(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		inMemRepo := newInMemoryNotificationRepo(
			model.Notification{ID: "n-1"},
			model.Notification{ID: "n-2"},
		)
		svc := NewNotificationService(inMemRepo)

		if err := svc.DeleteMany(t.Context(), []string{"n-1", "n-2"}); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("one not found", func(t *testing.T) {
		inMemRepo := newInMemoryNotificationRepo(model.Notification{ID: "n-1"})
		svc := NewNotificationService(inMemRepo)

		err := svc.DeleteMany(t.Context(), []string{"n-1", "missing"})
		if !errors.Is(err, ErrNotificationNotFound) {
			t.Errorf("expected ErrNotificationNotFound, got %v", err)
		}
	})
}

func TestNotificationService_CountWebhooks(t *testing.T) {
	inMemRepo := newInMemoryNotificationRepo(
		model.Notification{ID: "n-1"},
		model.Notification{ID: "n-2"},
		model.Notification{ID: "n-3"},
	)
	svc := NewNotificationService(inMemRepo)

	count, err := svc.CountWebhooks(t.Context())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if count != 3 {
		t.Errorf("expected 3, got %d", count)
	}
}

func TestNotificationService_CheckThresholds(t *testing.T) {
	events := make(chan webhookPayload, 8)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer r.Body.Close()

		var payload webhookPayload
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		events <- payload
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	inMemRepo := newInMemoryNotificationRepo(
		model.Notification{
			ID:             "n-1",
			URL:            srv.URL,
			Event:          model.EventThreshold,
			CountryISOCode: "NO",
			Threshold:      &model.Threshold{Field: model.FieldPm25, Operator: model.OperatorGreaterThan, Value: new(30.0)},
		},
		model.Notification{
			ID:             "n-2",
			URL:            srv.URL,
			Event:          model.EventThreshold,
			CountryISOCode: "NO",
			Threshold:      &model.Threshold{Field: model.FieldPm25, Operator: model.OperatorGreaterThan, Value: new(35.0)},
		},
		model.Notification{
			ID:             "n-3",
			URL:            srv.URL,
			Event:          model.EventThreshold,
			CountryISOCode: "SE",
			Threshold:      &model.Threshold{Field: model.FieldPm25, Operator: model.OperatorGreaterThan, Value: new(30.0)},
		},
	)
	svc := NewNotificationService(inMemRepo)

	svc.CheckThresholds(t.Context(), "NO", model.DashboardFeature{
		AirQuality: &model.AirQuality{PM25: 40, PM10: 20},
	})

	var received []webhookPayload
	for len(received) < 2 {
		select {
		case event := <-events:
			received = append(received, event)
		case <-time.After(3 * time.Second):
			t.Fatalf("timed out waiting for threshold notifications, got %d", len(received))
		}
	}

	select {
	case event := <-events:
		t.Fatalf("expected exactly 2 threshold notifications, got extra %+v", event)
	case <-time.After(200 * time.Millisecond):
	}

	gotByID := map[string]webhookPayload{}
	for _, event := range received {
		gotByID[event.ID] = event
		if event.Event != model.EventThreshold {
			t.Fatalf("expected THRESHOLD event, got %q", event.Event)
		}
		if event.Country != "NO" {
			t.Fatalf("expected payload country %q, got %q", "NO", event.Country)
		}
		if event.Details == nil {
			t.Fatal("expected threshold details in webhook payload")
		}
		if event.Details.Field != "pm25" {
			t.Fatalf("expected field %q, got %q", "pm25", event.Details.Field)
		}
		if event.Details.Operator != ">" {
			t.Fatalf("expected operator %q, got %q", ">", event.Details.Operator)
		}
		if event.Details.MeasuredValue != 40 {
			t.Fatalf("expected measured value 40, got %v", event.Details.MeasuredValue)
		}
	}

	if gotByID["n-1"].Details == nil || gotByID["n-1"].Details.Threshold != 30 {
		t.Fatalf("expected n-1 threshold value 30, got %+v", gotByID["n-1"].Details)
	}
	if gotByID["n-2"].Details == nil || gotByID["n-2"].Details.Threshold != 35 {
		t.Fatalf("expected n-2 threshold value 35, got %+v", gotByID["n-2"].Details)
	}
}
