package config

import (
	"strings"
	"testing"
)

// fakeEnv returns a getenv function that reads from a map.
func fakeEnv(m map[string]string) func(string) string {
	return func(key string) string { return m[key] }
}

func TestLoad(t *testing.T) {
	const url = "postgres://user:s3cret@db:5432/app"

	tests := []struct {
		name    string
		env     map[string]string
		want    Config
		wantErr bool
	}{
		{
			name: "all set",
			env:  map[string]string{"DATABASE_URL": url, "HTTP_ADDR": ":9000", "LOG_LEVEL": "debug"},
			want: Config{DatabaseURL: url, HTTPAddr: ":9000", LogLevel: "debug"},
		},
		{
			name: "only database url uses defaults",
			env:  map[string]string{"DATABASE_URL": url},
			want: Config{DatabaseURL: url, HTTPAddr: ":8080", LogLevel: "info"},
		},
		{
			name: "empty optional values use defaults",
			env:  map[string]string{"DATABASE_URL": url, "HTTP_ADDR": "", "LOG_LEVEL": ""},
			want: Config{DatabaseURL: url, HTTPAddr: ":8080", LogLevel: "info"},
		},
		{
			name:    "missing database url",
			env:     map[string]string{},
			wantErr: true,
		},
		{
			name:    "empty database url",
			env:     map[string]string{"DATABASE_URL": ""},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Load(fakeEnv(tt.env))

			if tt.wantErr {
				if err == nil {
					t.Fatal("expected an error, got nil")
				}
				if !strings.Contains(err.Error(), "DATABASE_URL") {
					t.Errorf("error should name the variable, got %q", err)
				}
				if strings.Contains(err.Error(), url) {
					t.Errorf("error must not contain the database url, got %q", err)
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}
