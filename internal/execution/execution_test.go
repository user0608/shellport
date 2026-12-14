package execution

import (
	"context"
	"encoding/json"
	"errors"
	"os/exec"
	"testing"
	"time"
)

func TestResultEncoding(t *testing.T) {
	code, duration, output := 3, int64(42), []byte{255}

	data, err := json.Marshal(Result{
		ID:       1,
		Status:   StatusFailed,
		Code:     &code,
		Duration: &duration,
		Output:   &output,
	})

	if err != nil {
		t.Fatal(err)
	}

	want := `{"exec_id":1,"status":"failed","exit_code":3,"output":"/w==","duration_ms":42}`

	if string(data) != want {
		t.Errorf("got %s, want %s", data, want)
	}
}

func TestRequest_Valid(t *testing.T) {
	tests := []struct {
		name string
		req  Request
		want bool
	}{
		{
			name: "valid request",
			req:  Request{ID: 1, Command: "echo hello"},
			want: true,
		},
		{
			name: "invalid ID",
			req:  Request{ID: 0, Command: "echo hello"},
			want: false,
		},
		{
			name: "empty command",
			req:  Request{ID: 1, Command: ""},
			want: false,
		},
		{
			name: "whitespace command",
			req:  Request{ID: 1, Command: " \t\n "},
			want: false,
		},
		{
			name: "empty request",
			req:  Request{},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.req.Valid(); got != tt.want {
				t.Errorf("Valid() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestExecute_Success(t *testing.T) {
	result, err := Execute(context.Background(), Request{
		ID:      1,
		Command: `echo "hello world"`,
	})

	if err != nil {
		t.Fatal(err)
	}

	if result.ID != 1 {
		t.Errorf("ID = %d, want 1", result.ID)
	}

	if result.Status != StatusSuccess {
		t.Errorf("Status = %q, want %q", result.Status, StatusSuccess)
	}

	if result.Code == nil || *result.Code != 0 {
		t.Errorf("expected exit code 0, got %v", result.Code)
	}

	if result.Output == nil || string(*result.Output) != "hello world\n" {
		t.Errorf("unexpected output: %v", result.Output)
	}

	if result.Duration == nil || *result.Duration < 0 {
		t.Error("expected a valid duration")
	}

	if result.Error != "" {
		t.Errorf("unexpected error: %s", result.Error)
	}
}

func TestExecute_InvalidRequest(t *testing.T) {
	tests := []struct {
		name string
		req  Request
	}{
		{
			name: "invalid ID",
			req:  Request{ID: 0, Command: "echo hello"},
		},
		{
			name: "empty command",
			req:  Request{ID: 1, Command: ""},
		},
		{
			name: "whitespace command",
			req:  Request{ID: 1, Command: " \t\n "},
		},
		{
			name: "empty executable",
			req:  Request{ID: 1, Command: `""`},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Execute(context.Background(), tt.req)

			if !errors.Is(err, ErrInvalidRequest) {
				t.Errorf("expected ErrInvalidRequest, got %v", err)
			}

			if result.Status != StatusInvalid {
				t.Errorf("Status = %q, want %q",
					result.Status, StatusInvalid)
			}

			if result.ID != tt.req.ID {
				t.Errorf("ID = %d, want %d",
					result.ID, tt.req.ID)
			}

			if result.Error == "" {
				t.Error("expected an error message")
			}

			if result.Code != nil {
				t.Error("expected nil exit code")
			}

			if result.Duration != nil {
				t.Error("expected nil duration")
			}
		})
	}
}

func TestExecute_InvalidSyntax(t *testing.T) {
	result, err := Execute(context.Background(), Request{
		ID:      1,
		Command: `echo "unclosed quote`,
	})

	if err == nil {
		t.Fatal("expected a parsing error")
	}

	if result.Status != StatusInvalid {
		t.Errorf("Status = %q, want %q",
			result.Status, StatusInvalid)
	}

	if result.Error == "" {
		t.Error("expected an error message")
	}
}

func TestExecute_CommandNotFound(t *testing.T) {
	result, err := Execute(context.Background(), Request{
		ID:      1,
		Command: "shellport-nonexistent-command-123456789",
	})

	if !errors.Is(err, exec.ErrNotFound) {
		t.Errorf("expected exec.ErrNotFound, got %v", err)
	}

	if result.Status != StatusFailed {
		t.Errorf("Status = %q, want %q",
			result.Status, StatusFailed)
	}

	if result.Code != nil {
		t.Error("expected nil exit code")
	}

	if result.Error == "" {
		t.Error("expected an error message")
	}

	if result.Duration == nil {
		t.Error("expected execution duration")
	}
}

func TestExecute_NonZeroExitCode(t *testing.T) {
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("bash not available")
	}

	result, err := Execute(context.Background(), Request{
		ID:      1,
		Command: `bash -c 'exit 7'`,
	})

	var exitErr *exec.ExitError

	if !errors.As(err, &exitErr) {
		t.Fatalf("expected *exec.ExitError, got %v", err)
	}

	if result.Status != StatusFailed {
		t.Errorf("Status = %q, want %q",
			result.Status, StatusFailed)
	}

	if result.Code == nil || *result.Code != 7 {
		t.Errorf("expected exit code 7, got %v", result.Code)
	}

	if result.Error == "" {
		t.Error("expected an error message")
	}
}

func TestExecute_CombinedOutput(t *testing.T) {
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("bash not available")
	}

	result, err := Execute(context.Background(), Request{
		ID:      1,
		Command: `bash -c 'echo stdout; echo stderr >&2'`,
	})

	if err != nil {
		t.Fatal(err)
	}

	if result.Output == nil {
		t.Fatal("expected output")
	}

	want := "stdout\nstderr\n"

	if got := string(*result.Output); got != want {
		t.Errorf("Output = %q, want %q", got, want)
	}
}

func TestExecute_NoImplicitShell(t *testing.T) {
	result, err := Execute(context.Background(), Request{
		ID:      1,
		Command: `echo hello | world`,
	})

	if err != nil {
		t.Fatal(err)
	}

	if result.Output == nil {
		t.Fatal("expected output")
	}

	want := "hello | world\n"

	if got := string(*result.Output); got != want {
		t.Errorf("Output = %q, want %q", got, want)
	}
}

func TestExecute_Canceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	result, err := Execute(ctx, Request{
		ID:      1,
		Command: "echo hello",
	})

	if !errors.Is(err, context.Canceled) {
		t.Errorf("expected context.Canceled, got %v", err)
	}

	if result.Status != StatusCanceled {
		t.Errorf("Status = %q, want %q",
			result.Status, StatusCanceled)
	}

	if result.Error != context.Canceled.Error() {
		t.Errorf("unexpected error message: %q", result.Error)
	}
}

func TestExecute_Timeout(t *testing.T) {
	if _, err := exec.LookPath("sleep"); err != nil {
		t.Skip("sleep not available")
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		100*time.Millisecond,
	)
	defer cancel()

	result, err := Execute(ctx, Request{
		ID:      1,
		Command: "sleep 10",
	})

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("expected context.DeadlineExceeded, got %v", err)
	}

	if result.Status != StatusTimeout {
		t.Errorf("Status = %q, want %q",
			result.Status, StatusTimeout)
	}

	if result.Error != context.DeadlineExceeded.Error() {
		t.Errorf("unexpected error message: %q", result.Error)
	}

	if result.Duration == nil {
		t.Error("expected execution duration")
	}
}
