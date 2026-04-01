package handler

import (
	"context"
	"encoding/json"
	"envdash/internal/model"
	"envdash/internal/repo"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type dashboardServiceStub struct {
	dashboard model.Dashboard
	err       error
}

func (s *dashboardServiceStub) GetDashboard(_ context.Context, _ string) (model.Dashboard, error) {
	return s.dashboard, s.err
}

func TestDashboardHandler_GetDashboard_ErrorMapping(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		wantStatus int
	}{
		{
			name:       "registration not found",
			err:        fmt.Errorf("get registration: %w", repo.ErrNotFound),
			wantStatus: http.StatusNotFound,
		},
		{
			name:       "internal error",
			err:        fmt.Errorf("boom"),
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := NewDashboardHandler("", &dashboardServiceStub{err: tt.err})

			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/dashboards/reg-1/", nil)
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)

			require.Equal(t, tt.wantStatus, rec.Code)

			var apiErr struct {
				Status int `json:"status"`
			}
			require.NoError(t, json.NewDecoder(rec.Body).Decode(&apiErr))
			assert.Equal(t, tt.wantStatus, apiErr.Status)
		})
	}
}
