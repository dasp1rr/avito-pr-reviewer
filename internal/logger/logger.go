package logger

import (
	"log/slog"
	"os"
)

func New() *slog.Logger {
	opts := &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}

	var handler slog.Handler = slog.NewJSONHandler(os.Stdout, opts)
	
	// В development можно использовать TextHandler для более читаемого вывода
	if os.Getenv("ENV") == "development" {
		handler = slog.NewTextHandler(os.Stdout, opts)
	}

	return slog.New(handler)
}

