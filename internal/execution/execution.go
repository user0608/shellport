package execution

import (
	"context"
	"errors"
	"log/slog"
	"os/exec"
	"regexp"
	"strings"
	"time"

	"github.com/google/shlex"

	"shellport/internal/session"
)

const (
	StatusSuccess  = "success"
	StatusFailed   = "failed"
	StatusCanceled = "canceled"
	StatusTimeout  = "timeout"
	StatusInvalid  = "invalid"
)

var ErrInvalidRequest = errors.New("invalid execution request")

type Request struct {
	ID      uint64 `json:"exec_id"`
	Command string `json:"command"`
}

func (r Request) Valid() bool {
	return r.ID > 0 && strings.TrimSpace(r.Command) != ""
}

type Result = session.Result

type Snapshot struct {
	Last Result
	Busy bool
}

// Hide the remainder after a credential marker, including quoted or multiword values.
var credentialMarker = regexp.MustCompile(`(?i)\b(?:authorization|bearer|[\w-]*(?:token|password|passwd|secret|api[-_]?key))\b["']?[:=\s]|://[^/\s@]+@|\b[0-9a-f]{64}\b`)

func commandPreview(command string, verbose bool) string {
	if match := credentialMarker.FindStringIndex(command); match != nil {
		command = command[:match[0]] + "[redacted]"
	}
	if !verbose {
		const limit = 120
		var end, count int
		for i := range command {
			if count == limit-3 {
				end = i
			}
			if count == limit {
				return command[:end] + "..."
			}
			count++
		}
	}
	return command
}

func Execute(ctx context.Context, req Request) (Result, error) {
	return execute(ctx, req, slog.Default())
}

func execute(ctx context.Context, req Request, logger *slog.Logger) (Result, error) {
	result := Result{
		ID: req.ID,
	}

	if !req.Valid() {
		result.Status = StatusInvalid
		result.Error = ErrInvalidRequest.Error()
		return result, ErrInvalidRequest
	}

	args, err := shlex.Split(req.Command)
	if err != nil {
		result.Status = StatusInvalid
		result.Error = err.Error()
		return result, err
	}

	if len(args) == 0 || args[0] == "" {
		result.Status = StatusInvalid
		result.Error = ErrInvalidRequest.Error()
		return result, ErrInvalidRequest
	}

	logger = logger.With("exec_id", req.ID)
	preview := commandPreview(req.Command, logger.Enabled(ctx, slog.LevelDebug))
	logger.InfoContext(ctx, "execution", "status", "starting", "command", preview)
	start := time.Now()

	cmd := exec.CommandContext(ctx, args[0], args[1:]...)
	// Nil Stdin supplies EOF. Also prevent inheriting the operator's terminal.
	configureTerminal(cmd)
	cmd.WaitDelay = 2 * time.Second // Bound waits for inherited output pipes after exit.

	output, err := cmd.CombinedOutput()

	duration := time.Since(start).Milliseconds()

	result.Output = &output
	result.Duration = &duration

	if cmd.ProcessState != nil {
		code := cmd.ProcessState.ExitCode()
		result.Code = &code
	}

	switch {
	case err == nil:
		result.Status = StatusSuccess

	case errors.Is(ctx.Err(), context.DeadlineExceeded):
		result.Status = StatusTimeout
		err = ctx.Err()

	case errors.Is(ctx.Err(), context.Canceled):
		result.Status = StatusCanceled
		err = ctx.Err()

	default:
		result.Status = StatusFailed
	}

	level := slog.LevelInfo
	if err != nil {
		result.Error = err.Error()
		level = slog.LevelError
		if result.Status == StatusCanceled || result.Status == StatusTimeout {
			level = slog.LevelWarn
		}
	}
	var exitCode any
	if result.Code != nil {
		exitCode = *result.Code
	}
	logger.Log(ctx, level, "execution", "status", result.Status, "exit_code", exitCode, "duration_ms", duration)
	return result, err
}
