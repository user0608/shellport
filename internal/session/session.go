package session

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"slices"
	"sync"
)

type Store struct {
	mu      sync.RWMutex
	entries map[string]*Session
}

type Result struct {
	ID       uint64  `json:"exec_id"`
	Status   string  `json:"status"`
	Code     *int    `json:"exit_code"`
	Output   *[]byte `json:"output,omitempty"`
	Error    string  `json:"error,omitempty"`
	Duration *int64  `json:"duration_ms,omitempty"`
}

type Session struct {
	mu     sync.Mutex
	closed bool
	last   Result
	cancel context.CancelFunc
	done   chan struct{}
}

func (r Result) clone() Result {
	if r.Code != nil {
		code := *r.Code
		r.Code = &code
	}
	if r.Duration != nil {
		duration := *r.Duration
		r.Duration = &duration
	}
	if r.Output != nil {
		output := slices.Clone(*r.Output)
		r.Output = &output
	}
	return r
}

func (s *Session) Last() Result {
	s.mu.Lock()
	last := s.last
	s.mu.Unlock()
	return last.clone()
}

func (s *Session) Busy() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.cancel != nil
}

func (s *Session) CanStart(id uint64) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.canStart(id)
}

func (s *Session) canStart(id uint64) bool {
	return !s.closed && s.cancel == nil && id > s.last.ID
}

func (s *Session) Begin(ctx context.Context, id uint64) (context.Context, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.canStart(id) || ctx.Err() != nil {
		return nil, false
	}
	ctx, s.cancel = context.WithCancel(ctx)
	s.done = make(chan struct{})
	s.last = Result{ID: id, Status: "running"}
	return ctx, true
}

func (s *Session) Finish(result Result) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cancel == nil || s.last.ID != result.ID {
		return false
	}
	s.last = result.clone()
	s.cancel()
	s.cancel = nil
	close(s.done)
	s.done = nil
	return true
}

func (s *Session) stop() <-chan struct{} {
	s.mu.Lock()
	s.closed = true
	cancel, done := s.cancel, s.done
	s.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	return done
}

type Summary struct {
	ID     string `json:"session_id"`
	Status string `json:"status"`
}

func NewStore() *Store {
	return &Store{entries: make(map[string]*Session)}
}

func (s *Store) Create() (string, bool) {
	var buf [32]byte
	rand.Read(buf[:])
	id := hex.EncodeToString(buf[:])
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.entries == nil {
		return "", false
	}
	s.entries[id] = &Session{}
	return id, true
}

func (s *Store) List() []Summary {
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := make([]Summary, 0, len(s.entries))
	for id, item := range s.entries {
		status := "idle"
		if item.Busy() {
			status = "running"
		}
		items = append(items, Summary{ID: id, Status: status})
	}
	return items
}

func (s *Store) Get(id string) (*Session, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	item, ok := s.entries[id]
	return item, ok
}

func (s *Store) Delete(id string) bool {
	s.mu.Lock()
	item, ok := s.entries[id]
	delete(s.entries, id)
	s.mu.Unlock()
	if ok {
		if done := item.stop(); done != nil {
			<-done
		}
	}
	return ok
}

func (s *Store) Close() {
	s.mu.Lock()
	entries := s.entries
	s.entries = nil
	s.mu.Unlock()
	var pending []<-chan struct{}
	for _, item := range entries {
		if done := item.stop(); done != nil {
			pending = append(pending, done)
		}
	}
	for _, done := range pending {
		<-done
	}
}
