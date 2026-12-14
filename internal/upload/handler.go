package upload

import (
	"errors"
	"mime"
	"net/http"
	"os"

	"shellport/internal/response"
)

type Handler struct {
	Root *os.Root
}

func (h Handler) Post(w http.ResponseWriter, r *http.Request) {
	media, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || media != "multipart/form-data" {
		response.Error(w, http.StatusBadRequest, "Expected multipart/form-data")
		return
	}
	reader, err := r.MultipartReader()
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Expected multipart/form-data")
		return
	}
	file, err := Receive(r.Context(), h.Root, reader)
	switch {
	case err == nil:
		response.JSON(w, http.StatusCreated, file)
	case errors.Is(err, os.ErrExist):
		response.Error(w, http.StatusConflict, "File already exists")
	case errors.Is(err, ErrStorage):
		response.Error(w, http.StatusInternalServerError, err.Error())
	default:
		response.Error(w, http.StatusBadRequest, err.Error())
	}
}
