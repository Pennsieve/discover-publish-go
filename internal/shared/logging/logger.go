package logging

import (
	"log/slog"
	"os"
)

// New returns a JSON slog.Logger writing to stderr at info level.
func New() *slog.Logger {
	return slog.New(slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
}
