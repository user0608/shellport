//go:build unix

package execution

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"shellport/internal/session"
)

func TestNonInteractiveCommand(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	for _, command := range []string{`cat`, `sh -c 'if cat </dev/tty; then exit 1; fi'`} {
		result, err := Execute(ctx, Request{ID: 1, Command: command})
		if err != nil || result.Status != StatusSuccess {
			t.Fatalf("%s: %s, %v", command, result.Status, err)
		}
	}
}

func TestTimeoutReleasesSession(t *testing.T) {
	h := Handler{Store: session.NewStore(), Timeout: 100 * time.Millisecond}
	id, _ := h.Store.Create()
	s, ok := h.Store.Get(id)
	if !ok {
		t.Fatal("missing session")
	}
	r := httptest.NewRequest("POST", "/session/"+id+"/exec", strings.NewReader(`{"exec_id":1,"command":"sleep 3"}`))
	r.SetPathValue("id", id)
	w := httptest.NewRecorder()
	h.Post(w, r)
	if w.Code != 504 || s.Last().Status != StatusTimeout || !s.CanStart(2) {
		t.Fatal(w.Code, w.Body)
	}
}
