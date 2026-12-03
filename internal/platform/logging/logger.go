package logging

import (
	"fmt"
	"io"
	"log/slog"
)

func New(
	out io.Writer,
	level string,
	format string,
) (*slog.Logger, error) {
	var logLevel slog.Level

	switch level {
	case "debug":
		logLevel = slog.LevelDebug
	case "info":
		logLevel = slog.LevelInfo
	case "warn":
		logLevel = slog.LevelWarn
	case "error":
		logLevel = slog.LevelError
	default:
		return nil, fmt.Errorf(
			"unsupported log level: %s", level,
		)
	}

	options := &slog.HandlerOptions{
		Level: logLevel,
	}

	var handler slog.Handler

	switch format {
	case "json":
		handler = slog.NewJSONHandler(out, options)
	case "text":
		handler = slog.NewTextHandler(out, options)
	default:
		return nil, fmt.Errorf(
			"unsupported log format: %s", format,
		)
	}

	return slog.New(handler), nil
}
