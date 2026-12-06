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

// fakePinger lets each test case decide what Ping does.
type fakePinger func(ctx context.Context) error

func (f fakePinger) Ping(ctx context.Context) error { return f(ctx) }

func TestHealthHandler(t *testing.T) {
	const secret = "password=s3cret host=db.internal"

	tests := []struct {
		name       string
		ping       fakePinger
		wantStatus int
		wantBody   string
	}{
		{
			name:       "database answers",
			ping:       func(ctx context.Context) error { return nil },
			wantStatus: http.StatusOK,
			wantBody:   `{"status":"ok"}`,
		},
		{
			name:       "database returns an error",
			ping:       func(ctx context.Context) error { return errors.New("connect failed: " + secret) },
			wantStatus: http.StatusServiceUnavailable,
			wantBody:   `{"status":"unavailable"}`,
		},
		{
			name: "database is stuck",
			ping: func(ctx context.Context) error {
				<-ctx.Done() // only returns when the handler timeout fires
				return ctx.Err()
			},
			wantStatus: http.StatusServiceUnavailable,
			wantBody:   `{"status":"unavailable"}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := healthHandler(tt.ping, 50*time.Millisecond)
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "/healthz", nil)

			start := time.Now()
			h.ServeHTTP(rec, req)

			if elapsed := time.Since(start); elapsed > time.Second {
				t.Errorf("handler took %v, it should respect the timeout", elapsed)
			}
			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			if got := rec.Body.String(); got != tt.wantBody {
				t.Errorf("body = %q, want %q", got, tt.wantBody)
			}
			// The body must never have error text or connection details.
			for _, leak := range []string{"s3cret", "db.internal", "connect failed", "deadline"} {
				if strings.Contains(rec.Body.String(), leak) {
					t.Errorf("body leaks %q: %q", leak, rec.Body.String())
				}
			}
		})
	}
}
