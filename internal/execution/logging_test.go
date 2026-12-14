package execution

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"
)

func TestCommandLogging(t *testing.T) {
	text := strings.Repeat("ñ", 130)
	for _, tc := range []struct {
		name  string
		level slog.Level
		want  string
	}{
		{"default", slog.LevelInfo, "echo " + strings.Repeat("ñ", 112) + "..."},
		{"verbose", slog.LevelDebug, "echo " + text + " --[redacted]"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var logs bytes.Buffer
			logger := slog.New(slog.NewTextHandler(&logs, &slog.HandlerOptions{Level: tc.level}))
			result, err := execute(t.Context(), Request{ID: 1, Command: "echo " + text + " --token=private"}, logger)
			if err != nil || result.Output == nil || !bytes.Contains(*result.Output, []byte("--token=private")) {
				t.Fatalf("command did not receive the original arguments: %v", err)
			}
			if strings.Count(logs.String(), "\n") != 2 || !strings.Contains(logs.String(), tc.want) || strings.Contains(logs.String(), "private") {
				t.Fatalf("unexpected log: %s", logs.String())
			}
		})
	}
}
