// Package logger builds the app logger.
package logger

import (
	"fmt"
	"io"
	"log/slog"
)

// New returns a JSON logger that writes to w.
// level is one of: debug, info, warn, error.
func New(w io.Writer, level string) (*slog.Logger, error) {
	var lvl slog.Level
	if err := lvl.UnmarshalText([]byte(level)); err != nil {
		// The level is not a secret, so it is fine to show it.
		return nil, fmt.Errorf("invalid LOG_LEVEL %q (use debug, info, warn or error)", level)
	}
	return slog.New(slog.NewJSONHandler(w, &slog.HandlerOptions{Level: lvl})), nil
}
