package session

import (
	"sync"
	"testing"
)

func TestConcurrentSessions(t *testing.T) {
	s := NewStore()
	var wg sync.WaitGroup
	for range 32 {
		wg.Go(func() {
			id, ok := s.Create()
			if !ok || id == "" {
				t.Error("session creation failed")
				return
			}
			if _, ok := s.Get(id); !ok || !s.Delete(id) || s.Delete(id) {
				t.Error("unexpected session lifecycle")
			}
		})
	}
	wg.Wait()
	if len(s.List()) != 0 {
		t.Fatal("sessions remain")
	}
	s.Close()
	if _, ok := s.Create(); ok {
		t.Fatal("closed store accepted a session")
	}
}

func TestDeleteCancelsOnlySelectedSession(t *testing.T) {
	s := NewStore()
	busyID, _ := s.Create()
	busy, _ := s.Get(busyID)
	ctx, ok := busy.Begin(t.Context(), 1)
	if !ok {
		t.Fatal("task rejected")
	}
	id, _ := s.Create()
	go func() {
		<-ctx.Done()
		busy.Finish(Result{ID: 1, Status: "canceled"})
	}()
	if !s.Delete(busyID) || ctx.Err() == nil || busy.Last().Status != "canceled" {
		t.Fatal("expected cancellation")
	}
	if _, ok := busy.Begin(t.Context(), 2); ok {
		t.Fatal("deleted session accepted work")
	}
	if items := s.List(); len(items) != 1 || items[0].ID != id || items[0].Status != "idle" {
		t.Fatal(items)
	}
}

func TestConcurrentBegin(t *testing.T) {
	var s Session
	var wg sync.WaitGroup
	accepted := make(chan uint64, 32)
	for id := uint64(1); id <= 32; id++ {
		wg.Go(func() {
			if _, ok := s.Begin(t.Context(), id); ok {
				accepted <- id
			}
		})
	}
	wg.Wait()
	if len(accepted) != 1 {
		t.Fatalf("accepted %d tasks", len(accepted))
	}
	id := <-accepted
	if !s.Busy() || s.Last().ID != id || s.Finish(Result{ID: id + 1}) {
		t.Fatal("wrong active task")
	}
	if !s.Finish(Result{ID: id, Status: "success"}) || s.Busy() {
		t.Fatal("finish failed")
	}
	if s.CanStart(id) || s.CanStart(id-1) || !s.CanStart(id+1) {
		t.Fatal("invalid ID ordering")
	}
}

func TestLastResult(t *testing.T) {
	var s Session
	s.Begin(t.Context(), 1)
	data := []byte("ok")
	code, duration := 0, int64(12)
	s.Finish(Result{ID: 1, Status: "success", Output: &data, Code: &code, Duration: &duration})
	data[0], code, duration = 'x', 1, 0
	got := s.Last()
	if string(*got.Output) != "ok" || *got.Code != 0 || *got.Duration != 12 {
		t.Fatal(got)
	}
	(*got.Output)[0] = 'y'
	if string(*s.Last().Output) != "ok" {
		t.Fatal("mutable stored output")
	}
	s.Begin(t.Context(), 2)
	if s.Finish(got) || s.Last().Output != nil || s.Last().Status != "running" {
		t.Fatal("stale result")
	}
	s.Finish(Result{ID: 2, Status: "failed"})
	if s.Last().Status != "failed" {
		t.Fatal(s.Last())
	}
}

func TestCloseCancelsAllBeforeWaiting(t *testing.T) {
	store := NewStore()
	id1, _ := store.Create()
	id2, _ := store.Create()
	a, _ := store.Get(id1)
	b, _ := store.Get(id2)
	x, _ := a.Begin(t.Context(), 1)
	y, _ := b.Begin(t.Context(), 1)
	go func() {
		<-x.Done()
		<-y.Done()
		a.Finish(Result{ID: 1, Status: "canceled"})
		b.Finish(Result{ID: 1, Status: "canceled"})
	}()
	store.Close()
	if a.Busy() || b.Busy() || len(store.List()) != 0 {
		t.Fatal("unfinished shutdown")
	}
}
