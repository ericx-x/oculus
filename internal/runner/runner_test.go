package runner

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"
)

func newTestLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestRunner(t *testing.T) {
	ctx := context.Background()

	testCases := [][]string{
		{"ls", "-la"},
		{"echo", "test execution"},
	}

	for _, cmd := range testCases {
		if err := Run(ctx, cmd, newTestLogger()); err != nil {
			t.Errorf("Run(%v) returned unexpected error: %v", cmd, err)
		}
	}
}

func TestRunner_EmptyCommand(t *testing.T) {
	ctx := context.Background()

	if err := Run(ctx, []string{}, newTestLogger()); err == nil {
		t.Errorf("expected error for empty command, got nil")
	}
}

func TestRunner_SequentialKill(t *testing.T) {
	ctx := context.Background()

	// Start a command and immediately start another to test killing previous command
	if err := Run(ctx, []string{"sleep", "5"}, newTestLogger()); err != nil {
		t.Fatalf("first Run failed: %v", err)
	}

	time.Sleep(50 * time.Millisecond)

	if err := Run(ctx, []string{"echo", "overridden"}, newTestLogger()); err != nil {
		t.Fatalf("second Run failed: %v", err)
	}
}
