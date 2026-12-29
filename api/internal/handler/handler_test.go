package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"ai-usage-tracker/api/internal/service"
)

// fakeRepo simula o banco, para testar as respostas HTTP sem DynamoDB.
type fakeRepo struct {
	saveError error
}

func (f fakeRepo) Save(context.Context, service.Event) error { return f.saveError }
func (f fakeRepo) ListRecent(context.Context, string, int) ([]service.Event, error) {
	return nil, nil
}
func (f fakeRepo) ListByMonth(context.Context, string, string) ([]service.Event, error) {
	return nil, nil
}
func (f fakeRepo) Ping(context.Context) error { return nil }

const validBody = `{"event_id":"8f14e45f-ceea-4c6a-a1b2-3d4e5f6a7b8c","developer_id":"dev-1",
"tool":"devin","quantity":1,"cost_usd":2,"timestamp":"2025-01-10T10:00:00Z"}`

func TestStatusCodes(t *testing.T) {
	tests := []struct {
		name, method, path, body string
		repo                     fakeRepo
		want                     int
	}{
		{"evento criado", "POST", "/events", validBody, fakeRepo{}, http.StatusCreated},
		{"evento inválido", "POST", "/events", `{"tool":"x"}`, fakeRepo{}, http.StatusBadRequest},
		{"JSON quebrado", "POST", "/events", `{`, fakeRepo{}, http.StatusBadRequest},
		{"evento duplicado", "POST", "/events", validBody, fakeRepo{service.ErrDuplicateEvent}, http.StatusConflict},
		{"limit inválido", "GET", "/developers/dev-1/events?limit=101", "", fakeRepo{}, http.StatusBadRequest},
		{"month inválido", "GET", "/developers/dev-1/summary?month=abc", "", fakeRepo{}, http.StatusBadRequest},
		{"developer sem dados", "GET", "/developers/ninguem/summary", "", fakeRepo{}, http.StatusNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
			response := httptest.NewRecorder()

			Routes(service.New(tt.repo)).ServeHTTP(response, request)

			if response.Code != tt.want {
				t.Errorf("status %d, esperava %d: %s", response.Code, tt.want, response.Body)
			}
		})
	}
}
