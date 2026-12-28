package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestProbeRoutes(t *testing.T) {
	for _, tc := range []struct {
		name     string
		path     string
		pingErr  error
		wantCode int
		wantBody string
	}{
		{"live", "/health", errors.New("offline"), http.StatusOK, `{"status":"ok"}`},
		{"ready", "/ready", nil, http.StatusOK, `{"status":"ready"}`},
		{"offline", "/ready", errors.New("private details"), http.StatusServiceUnavailable, `{"error":"database unavailable"}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			ping := func(ctx context.Context) error {
				calls++
				if deadline, ok := ctx.Deadline(); !ok || time.Until(deadline) > time.Second {
					t.Error("database probe needs a deadline of at most one second")
				}
				return tc.pingErr
			}
			mux := routes(NewTaskHandler(&fakeTaskService{}), ping)
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tc.path, nil))

			wantCalls := 0
			if tc.path == "/ready" {
				wantCalls = 1
			}
			if calls != wantCalls {
				t.Errorf("got %d database calls, want %d", calls, wantCalls)
			}
			if rec.Code != tc.wantCode || strings.TrimSpace(rec.Body.String()) != tc.wantBody {
				t.Errorf("got %d %s, want %d %s", rec.Code, rec.Body, tc.wantCode, tc.wantBody)
			}
			if got := rec.Header().Get("Content-Type"); got != "application/json" {
				t.Errorf("got Content-Type %q, want application/json", got)
			}
		})
	}
}
