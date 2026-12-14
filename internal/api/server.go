package api

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"sync"
	"time"

	"shellport/internal/auth"
	"shellport/internal/response"
	"shellport/internal/session"
)

type server struct {
	token    auth.Token
	mux      *http.ServeMux
	mu       sync.Mutex
	stopping bool
	sessions *session.Store
	active   sync.WaitGroup
}

func newServer(root *os.Root, timeout time.Duration) *server {
	s := &server{token: auth.NewToken(), sessions: session.NewStore()}
	s.mux = routes(s.sessions, root, timeout)
	return s
}

func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if !s.token.Valid(r.Header.Values("Authorization")) {
		w.Header().Set("WWW-Authenticate", "Bearer")
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	s.mu.Lock()
	if s.stopping {
		s.mu.Unlock()
		response.Error(w, http.StatusServiceUnavailable, "Service stopping")
		return
	}
	s.active.Add(1)
	s.mu.Unlock()
	defer s.active.Done()
	s.mux.ServeHTTP(w, r)
}

func (s *server) stop() {
	s.mu.Lock()
	s.stopping = true
	s.mu.Unlock()
	s.sessions.Close()
}

func Serve(ctx context.Context, address, dir, version string, timeout time.Duration) error {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()
	listener, err := net.Listen("tcp", address)
	if err != nil {
		return err
	}
	defer listener.Close()
	s := newServer(root, timeout)
	httpServer := &http.Server{
		Handler:           s,
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       time.Minute,
	}
	if _, err := fmt.Printf("ShellPort %s\nListening: %s\nToken: %s\n", version, listener.Addr(), s.token); err != nil {
		return err
	}
	result := make(chan error, 1)
	go func() { result <- httpServer.Serve(listener) }()
	select {
	case err = <-result:
	case <-ctx.Done():
	}
	s.stop()
	shutdown, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if httpServer.Shutdown(shutdown) != nil {
		httpServer.Close()
	}
	s.active.Wait()
	return err
}
