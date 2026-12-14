package integration

import (
	"bufio"
	"context"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"
)

func readStartupLine(t *testing.T, scanner *bufio.Scanner, prefix string) string {
	t.Helper()
	if !scanner.Scan() {
		if err := scanner.Err(); err != nil {
			t.Fatalf("reading %q: %v", prefix, err)
		}
		t.Fatalf("missing startup line for %q", prefix)
	}
	value, ok := strings.CutPrefix(scanner.Text(), prefix)
	if !ok || value == "" {
		t.Fatalf("invalid startup line for %q", prefix)
	}
	return value
}

func TestBinary(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Unix signals required")
	}
	dir := t.TempDir()
	binary := filepath.Join(dir, "shellport")
	if out, err := exec.CommandContext(t.Context(), "go", "build", "-o", binary, "shellport").CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	if err := exec.CommandContext(t.Context(), binary, "-d", filepath.Join(dir, "missing")).Run(); err == nil {
		t.Fatal("accepted missing directory")
	}
	previous := ""
	for _, signal := range []os.Signal{os.Interrupt, syscall.SIGTERM} {
		ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, binary, "--port", "0", "--bind", "127.0.0.1", "--dir", dir)
		pipe, err := cmd.StdoutPipe()
		if err != nil {
			t.Fatal(err)
		}
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		scanner := bufio.NewScanner(pipe)
		readStartupLine(t, scanner, "ShellPort ")
		address := readStartupLine(t, scanner, "Listening: ")
		token := readStartupLine(t, scanner, "Token: ")
		url := "http://" + address + "/session"
		if token == previous || len(token) != 64 {
			t.Fatal("invalid token rotation")
		}
		for key, code := range map[string]int{previous: 401, token: 200} {
			r, err := http.NewRequestWithContext(ctx, "GET", url, nil)
			if err != nil {
				t.Fatal(err)
			}
			r.Header.Set("Authorization", "Bearer "+key)
			res, err := http.DefaultClient.Do(r)
			if err != nil {
				t.Fatal(err)
			}
			res.Body.Close()
			if res.StatusCode != code {
				t.Fatalf("expected %d, got %d", code, res.StatusCode)
			}
		}
		if err := cmd.Process.Signal(signal); err != nil {
			t.Fatal(err)
		}
		if err := cmd.Wait(); err != nil {
			t.Fatal(err)
		}
		previous = token
	}
}
