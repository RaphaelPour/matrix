package internal

import (
	"log/slog"
	"testing"

	"github.com/alecthomas/assert/v2"
)

func TestContext(t *testing.T) {
	logger := slog.Default()
	ctx := ContextWithLogger(t.Context(), logger)
	assert.NotPanics(t, func() {
		actual := LoggerFromContext(ctx)
		assert.Equal(t, logger, actual)
	})

	assert.Panics(t, func() {
		_ = LoggerFromContext(t.Context())
	})
}
