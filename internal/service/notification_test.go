package service

import (
	"context"
	"encoding/json"
	"envdash/internal/model"
	"envdash/internal/repo"
	"envdash/internal/util"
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

func (r *inMemoryNotificationRepo) GetByEvent(_ context.Context, event string) ([]model.Notification, error) {
	var out []model.Notification
	for _, n := range r.data {
		if string(n.Event) == event {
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

func TestNotify_MatchingSubscriber(t *testing.T) {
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
}

func TestNotify_EmptyCountryMatchesAll(t *testing.T) {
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
}

func TestNotify_CountryMismatchSkipped(t *testing.T) {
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
}

func TestNotify_EventMismatchSkipped(t *testing.T) {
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
}

func TestNotify_MultipleSubscribers(t *testing.T) {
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
}
