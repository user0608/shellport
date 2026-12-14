package execution

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os/exec"

	"shellport/internal/response"
	"shellport/internal/session"
)

type Handler struct {
	Store *session.Store
}

func (h Handler) Get(w http.ResponseWriter, r *http.Request) {
	s, ok := h.Store.Get(r.PathValue("id"))
	if !ok {
		response.Error(w, http.StatusNotFound, "Session not found")
		return
	}
	last := s.Last()
	if last.ID == 0 {
		response.Error(w, http.StatusNotFound, "No execution found")
		return
	}
	response.JSON(w, http.StatusOK, last)
}

func (h Handler) Post(w http.ResponseWriter, r *http.Request) {
	var req Request
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	if d.Decode(&req) != nil || d.Decode(new(any)) != io.EOF {
		response.Error(w, http.StatusBadRequest, "Invalid execution request")
		return
	}
	if !req.Valid() {
		response.Error(w, http.StatusBadRequest, "Expected a positive exec_id and a non-empty command")
		return
	}
	s, ok := h.Store.Get(r.PathValue("id"))
	if !ok {
		response.Error(w, http.StatusNotFound, "Session not found")
		return
	}
	ctx, ok := s.Begin(r.Context(), req.ID)
	if !ok {
		response.Error(w, http.StatusConflict, "Session busy or stale exec_id")
		return
	}

	result, err := Execute(ctx, req)
	s.Finish(result)

	if err != nil {
		switch result.Status {
		case StatusInvalid:
			response.JSON(w, http.StatusBadRequest, result)

		case StatusCanceled:
			response.JSON(w, http.StatusRequestTimeout, result)

		case StatusTimeout:
			response.JSON(w, http.StatusGatewayTimeout, result)

		case StatusFailed:
			var exitErr *exec.ExitError

			if errors.As(err, &exitErr) {
				response.JSON(w, http.StatusOK, result)
			} else {
				response.JSON(w, http.StatusInternalServerError, result)
			}

		default:
			response.JSON(w, http.StatusInternalServerError, result)
		}

		return
	}

	response.JSON(w, http.StatusOK, result)
}
