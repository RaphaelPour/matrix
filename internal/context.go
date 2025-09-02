package internal

import (
	"context"
	"log/slog"
)

type key int

const (
	contextLoggerKey key = iota
)

func ContextWithLogger(ctx context.Context, logger *slog.Logger) context.Context {
	return context.WithValue(ctx, contextLoggerKey, logger)
}

func LoggerFromContext(ctx context.Context) *slog.Logger {
	logger, ok := ctx.Value(contextLoggerKey).(*slog.Logger)
	if !ok {
		panic("context has no logger")
	}
	return logger
}
