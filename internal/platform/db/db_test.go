package db

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"
)

// The password in these URLs must never show up in an error.
const password = "s3cret-pass"

func TestConnectErrorsDoNotLeakPassword(t *testing.T) {
	tests := []struct {
		name string
		url  string
	}{
		{name: "malformed url (bad port)", url: "postgres://user:" + password + "@localhost:notaport/app"},
		{name: "malformed url (bad scheme chars)", url: "postgres://user:" + password + "@local host/app"},
		{name: "unreachable host", url: "postgres://user:" + password + "@127.0.0.1:1/app?connect_timeout=1"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()

			pool, err := Connect(ctx, tt.url)
			if err == nil {
				pool.Close()
				t.Fatal("expected an error, got nil")
			}
			if strings.Contains(err.Error(), password) {
				t.Errorf("error leaks the password: %q", err)
			}
		})
	}
}

// This one needs a real Postgres. It is skipped when TEST_DATABASE_URL is not set,
// so CI (which has no Postgres) does not fail.
func TestConnectWithRealDatabase(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := Connect(ctx, url)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		t.Errorf("ping failed: %v", err)
	}
}
