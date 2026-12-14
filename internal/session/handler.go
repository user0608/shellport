package session

import (
	"net/http"

	"shellport/internal/response"
)

type Handler struct {
	Store *Store
}

func (s Handler) Create(w http.ResponseWriter, r *http.Request) {
	if r.ContentLength != 0 {
		response.Error(w, http.StatusBadRequest, "Expected an empty body")
		return
	}
	id, ok := s.Store.Create()
	if !ok {
		response.Error(w, http.StatusServiceUnavailable, "Service stopping")
		return
	}
	response.JSON(w, http.StatusCreated, map[string]string{"session_id": id})
}

func (s Handler) List(w http.ResponseWriter, _ *http.Request) {
	response.JSON(w, http.StatusOK, map[string]any{"sessions": s.Store.List()})
}

func (s Handler) Delete(w http.ResponseWriter, r *http.Request) {
	if !s.Store.Delete(r.PathValue("id")) {
		response.Error(w, http.StatusNotFound, "Session not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
