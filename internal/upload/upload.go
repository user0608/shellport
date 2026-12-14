package upload

import (
	"context"
	"crypto/rand"
	"errors"
	"io"
	"mime"
	"mime/multipart"
	"os"
	"path/filepath"
	"regexp"
)

var dataName = regexp.MustCompile(`^[\pL\pN][\pL\pN_. -]*$`)
var ErrStorage = errors.New("Cannot store upload")

type File struct {
	Filename string `json:"filename"`
	Size     int64  `json:"size"`
}

func Receive(ctx context.Context, root *os.Root, reader *multipart.Reader) (File, error) {
	part, err := reader.NextRawPart()
	if err != nil || part.FormName() != "file" {
		return File{}, errors.New("Expected one file")
	}
	_, params, err := mime.ParseMediaType(part.Header.Get("Content-Disposition"))
	name := params["filename"]
	if err != nil || len(name) > 255 || !filepath.IsLocal(name) || !dataName.MatchString(name) {
		return File{}, errors.New("Invalid data filename")
	}
	tmp := ".upload-" + rand.Text()
	f, err := root.OpenFile(tmp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return File{}, ErrStorage
	}
	defer root.Remove(tmp)
	n, copyErr := io.Copy(f, part)
	closeErr := f.Close()
	var diskErr *os.PathError
	if closeErr != nil || errors.As(copyErr, &diskErr) {
		return File{}, ErrStorage
	}
	if copyErr != nil {
		return File{}, errors.New("Incomplete upload")
	}
	if _, err := reader.NextRawPart(); err != io.EOF || ctx.Err() != nil {
		return File{}, errors.New("Expected one complete file")
	}
	if err := root.Link(tmp, name); err != nil {
		if errors.Is(err, os.ErrExist) {
			return File{}, os.ErrExist
		}
		return File{}, ErrStorage
	}
	return File{Filename: name, Size: n}, nil
}
