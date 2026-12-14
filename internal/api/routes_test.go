package api

import (
	"encoding/json"
	"strings"
	"testing"

	"shellport/internal/session"
)

func sessionPath(t *testing.T, a *testServer) string {
	t.Helper()
	w := call(a, "POST", "/session", "")
	var data map[string]string
	if w.Code != 201 || json.Unmarshal(w.Body.Bytes(), &data) != nil || data["session_id"] == "" {
		t.Fatal(w.Body)
	}
	return "/session/" + data["session_id"]
}

func TestSessionTaskState(t *testing.T) {
	a := fixture(t)
	path := sessionPath(t, a)
	s, ok := a.sessions.Get(strings.TrimPrefix(path, "/session/"))
	if !ok {
		t.Fatal("missing session")
	}
	if _, ok := s.Begin(t.Context(), 1); !ok {
		t.Fatal("task rejected")
	}
	defer s.Finish(session.Result{ID: 1, Status: "canceled"})
	for _, url := range []string{"/session", path + "/exec"} {
		if w := call(a, "GET", url, ""); w.Code != 200 || !strings.Contains(w.Body.String(), `"status":"running"`) {
			t.Fatal(w.Code, w.Body)
		}
	}
	const next = `{"exec_id":2,"command":"go version"}`
	if w := call(a, "POST", path+"/exec", next); w.Code != 409 {
		t.Fatal(w.Code)
	}
	s.Finish(session.Result{ID: 1, Status: "success"})
	if w := call(a, "POST", path+"/exec", `{"exec_id":1,"command":"example"}`); w.Code != 409 {
		t.Fatal(w.Code)
	}
	if w := call(a, "POST", path+"/exec", next); w.Code != 200 || !strings.Contains(w.Body.String(), `"status":"success"`) {
		t.Fatal(w.Code, w.Body)
	}
	if w := call(a, "GET", path+"/exec", ""); w.Code != 200 || !strings.Contains(w.Body.String(), `"exec_id":2`) {
		t.Fatal(w.Code, w.Body)
	}
}

func TestSessionAndExecutionRoutes(t *testing.T) {
	const query = `{"exec_id":1,"command":"go version"}`
	a := fixture(t)
	path := sessionPath(t, a)
	exec := path + "/exec"
	if w := call(a, "GET", exec, ""); w.Code != 404 || !strings.Contains(w.Body.String(), "No execution found") {
		t.Fatal(w.Body)
	}
	post := call(a, "POST", exec, query)
	if post.Code != 200 || !strings.Contains(post.Body.String(), `"status":"success"`) {
		t.Fatal(post.Code, post.Body)
	}
	if w := call(a, "GET", exec, ""); w.Code != 200 || w.Body.String() != post.Body.String() {
		t.Fatal(w.Code, w.Body)
	}
	if w := call(a, "POST", exec, query); w.Code != 409 {
		t.Fatal(w.Code, w.Body)
	}
	failed := call(a, "POST", exec, `{"exec_id":2,"command":"go version -invalid-flag"}`)
	if failed.Code != 200 || !strings.Contains(failed.Body.String(), `"status":"failed"`) {
		t.Fatal(failed.Code, failed.Body)
	}
	if w := call(a, "GET", exec, ""); w.Code != 200 || w.Body.String() != failed.Body.String() {
		t.Fatal(w.Code, w.Body)
	}
	if w := call(a, "GET", "/session", ""); w.Code != 200 || !strings.Contains(w.Body.String(), "idle") {
		t.Fatal(w.Body)
	}
	if w := call(a, "DELETE", path, ""); w.Code != 204 || w.Body.Len() != 0 {
		t.Fatal(w.Code, w.Body)
	}
	if w := call(a, "POST", exec, query); w.Code != 404 || !strings.Contains(w.Body.String(), "Session not found") {
		t.Fatal(w.Body)
	}
}
