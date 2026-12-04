package main

import (
	"context"
	"log/slog"
	"testing"

	"github.com/r2b1d1/artp/internal/config"
)

func TestNewLoggerLevels(t *testing.T) {
	cases := []struct {
		level   int
		enabled slog.Level
		off     slog.Level
	}{
		{0, slog.LevelError, slog.LevelWarn},
		{2, slog.LevelWarn, slog.LevelInfo},
		{3, slog.LevelInfo, slog.LevelDebug},
		{4, slog.LevelDebug, slog.LevelDebug - 1},
	}
	for _, c := range cases {
		l := newLogger(config.Logging{Level: c.level})
		if !l.Enabled(context.Background(), c.enabled) {
			t.Errorf("level %d should log %v", c.level, c.enabled)
		}
		if l.Enabled(context.Background(), c.off) {
			t.Errorf("level %d should not log %v", c.level, c.off)
		}
	}
}

func TestRandomID(t *testing.T) {
	a, err := randomID()
	if err != nil {
		t.Fatal(err)
	}
	b, _ := randomID()
	if len(a) != 16 || a == b {
		t.Fatalf("got %q and %q", a, b)
	}
}
