package api

import (
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

type testServer struct {
	*server
	root *os.Root
}

func fixture(t *testing.T) *testServer {
	t.Helper()
	root, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	s := newServer(root, 0)
	t.Cleanup(func() {
		s.stop()
		s.active.Wait()
		root.Close()
	})
	return &testServer{server: s, root: root}
}

func call(a *testServer, method, path, body string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	r.Header.Set("Authorization", "Bearer "+string(a.token))
	w := httptest.NewRecorder()
	a.ServeHTTP(w, r)
	return w
}

func TestRoutingErrors(t *testing.T) {
	s := fixture(t)
	for path, allow := range map[string]string{
		"/session":              "GET, HEAD, POST",
		"/session/example":      "DELETE",
		"/session/example/exec": "GET, HEAD, POST",
		"/upload":               "POST",
	} {
		w := call(s, "PUT", path, "")
		if w.Code != 405 || w.Header().Get("Allow") != allow || w.Header().Get("Content-Type") != "application/json" {
			t.Errorf("%s: %d %v", path, w.Code, w.Header())
		}
	}
	if w := call(s, "GET", "/missing", ""); w.Code != 404 {
		t.Fatal(w.Code)
	}
	s.stop()
	if w := call(s, "POST", "/session", ""); w.Code != 503 {
		t.Fatal(w.Code)
	}
}

func TestUnauthorized(t *testing.T) {
	a := fixture(t)
	w := httptest.NewRecorder()
	a.ServeHTTP(w, httptest.NewRequest("GET", "/session", nil))
	if w.Code != 401 || w.Header().Get("WWW-Authenticate") != "Bearer" || strings.Contains(w.Body.String(), string(a.token)) {
		t.Fatal("invalid authentication response")
	}
}
