package upload

import (
	"bytes"
	"mime/multipart"
	"net/http/httptest"
	"os"
	"testing"
)

func uploadFixture(t *testing.T) Handler {
	t.Helper()
	root, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { root.Close() })
	return Handler{Root: root}
}

func uploadRequest(h Handler, broken bool, names ...string) int {
	var buf bytes.Buffer
	m := multipart.NewWriter(&buf)
	for _, name := range names {
		part, _ := m.CreateFormFile("file", name)
		part.Write([]byte{0, 1, 255})
	}
	if !broken {
		m.Close()
	}
	r := httptest.NewRequest("POST", "/upload", &buf)
	r.Header.Set("Content-Type", m.FormDataContentType())
	w := httptest.NewRecorder()
	h.Post(w, r)
	return w.Code
}

func TestUploads(t *testing.T) {
	a := uploadFixture(t)
	for _, names := range [][]string{nil, {"../data.csv"}, {`dir\data.txt`}, {"/data.pdf"}, {"a.txt", "b.txt"}} {
		if got := uploadRequest(a, false, names...); got != 400 {
			t.Fatalf("%v: %d", names, got)
		}
	}
	if got := uploadRequest(a, true, "incomplete.txt"); got != 400 {
		t.Fatal(got)
	}
	entries, err := os.ReadDir(a.Root.Name())
	if err != nil || len(entries) != 0 {
		t.Fatal(entries, err)
	}
	codes := make(chan int, 2)
	for range 2 {
		go func() { codes <- uploadRequest(a, false, "data.csv") }()
	}
	x, y := <-codes, <-codes
	if !(x == 201 && y == 409 || x == 409 && y == 201) {
		t.Fatal(x, y)
	}
	data, err := a.Root.ReadFile("data.csv")
	if err != nil || !bytes.Equal(data, []byte{0, 1, 255}) {
		t.Fatal(data, err)
	}
	if err := a.Root.Symlink("data.csv", "link.csv"); err != nil {
		t.Skip(err)
	}
	if got := uploadRequest(a, false, "link.csv"); got != 409 {
		t.Fatal(got)
	}
}

func TestUploadExtensions(t *testing.T) {
	a := uploadFixture(t)
	for _, name := range []string{"archivo.tar.gz", "informe anual.pdf", "notas", "datos.ñ"} {
		t.Run(name, func(t *testing.T) {
			if got := uploadRequest(a, false, name); got != 201 {
				t.Fatalf("expected 201, got %d", got)
			}
			info, err := a.Root.Lstat(name)
			if err != nil {
				t.Fatal(err)
			}
			if !info.Mode().IsRegular() || info.Mode().Perm()&0111 != 0 {
				t.Fatalf("unexpected file mode: %v", info.Mode())
			}
		})
	}
}
