package execution

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"shellport/internal/session"
)

const query = `{"exec_id":1,"command":"pwd"}`

func TestInvalidExecRequests(t *testing.T) {
	h := Handler{Store: session.NewStore()}
	id, _ := h.Store.Create()
	for name, body := range map[string]string{
		"missing command":   `{"exec_id":1}`,
		"empty command":     `{"exec_id":1,"command":" \n"}`,
		"negative id":       `{"exec_id":-1,"command":"pwd"}`,
		"missing id":        `{"command":"pwd"}`,
		"additional object": query + "{}",
		"legacy operation":  `{"exec_id":1,"operation":"status","params":{}}`,
		"unknown field":     `{"exec_id":1,"command":"pwd","extra":true}`,
	} {
		t.Run(name, func(t *testing.T) {
			w := httptest.NewRecorder()
			r := httptest.NewRequest("POST", "/session/"+id+"/exec", strings.NewReader(body))
			r.SetPathValue("id", id)
			h.Post(w, r)
			if w.Code != 400 || !json.Valid(w.Body.Bytes()) {
				t.Fatalf("%d: %s", w.Code, w.Body)
			}
		})
	}
}

func TestUnknownSession(t *testing.T) {
	h := Handler{Store: session.NewStore()}
	w := httptest.NewRecorder()
	r := httptest.NewRequest("GET", "/session/missing/exec", nil)
	r.SetPathValue("id", "missing")
	h.Get(w, r)
	if w.Code != 404 || strings.TrimSpace(w.Body.String()) != `{"error":"Session not found"}` {
		t.Fatal(w.Code, w.Body)
	}
}
