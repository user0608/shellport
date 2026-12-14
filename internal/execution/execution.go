package execution

import (
	"context"
	"errors"
	"os/exec"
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

func Execute(ctx context.Context, req Request) (Result, error) {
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

	start := time.Now()

	cmd := exec.CommandContext(ctx, args[0], args[1:]...)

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

	if err != nil {
		result.Error = err.Error()
	}

	return result, err
}
