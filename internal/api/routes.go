package api

import (
	"net/http"
	"os"
	"time"

	"shellport/internal/execution"
	"shellport/internal/response"
	"shellport/internal/session"
	"shellport/internal/upload"
)

func routes(store *session.Store, root *os.Root, timeout time.Duration) *http.ServeMux {
	mux := http.NewServeMux()
	sessions := session.Handler{Store: store}
	executions := execution.Handler{Store: store, Timeout: timeout}
	uploads := upload.Handler{Root: root}

	mux.HandleFunc("POST /session", sessions.Create)
	mux.HandleFunc("GET /session", sessions.List)
	mux.HandleFunc("DELETE /session/{id}", sessions.Delete)
	mux.HandleFunc("POST /session/{id}/exec", executions.Post)
	mux.HandleFunc("GET /session/{id}/exec", executions.Get)
	mux.HandleFunc("POST /upload", uploads.Post)

	mux.HandleFunc("/session", methodNotAllowed("GET, HEAD, POST"))
	mux.HandleFunc("/session/{id}", methodNotAllowed("DELETE"))
	mux.HandleFunc("/session/{id}/exec", methodNotAllowed("GET, HEAD, POST"))
	mux.HandleFunc("/upload", methodNotAllowed("POST"))
	mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
		response.Error(w, http.StatusNotFound, "Route not found")
	})
	return mux
}

func methodNotAllowed(allow string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Allow", allow)
		response.Error(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}
