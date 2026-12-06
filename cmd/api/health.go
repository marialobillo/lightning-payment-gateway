package main

import (
	"context"
	"net/http"
	"time"
)

// pinger is the only thing the health handler needs from the database.
// *pgxpool.Pool has this method, and tests use a fake.
type pinger interface {
	Ping(ctx context.Context) error
}

// healthHandler answers 200 when the database answers a ping within timeout,
// and 503 when it does not. The body only says the status: it never has
// error text or connection details.
func healthHandler(p pinger, timeout time.Duration) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), timeout)
		defer cancel()

		w.Header().Set("Content-Type", "application/json")
		if err := p.Ping(ctx); err != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`{"status":"unavailable"}`))
			return
		}
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})
}
