package kringler

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"testing"
	"text/template"
)

func TestCreateMessagesForGiversReusesTemplate(t *testing.T) {
	dir := t.TempDir()
	// Writing Alice's message replaces the template before Bob's turn.
	path := filepath.Join(dir, "Alice.txt")
	if err := os.WriteFile(path, []byte(testTemplate), 0o600); err != nil {
		t.Fatal(err)
	}
	k := &Kringler{Assignments: []KringlerAssignment{
		{Giver: "Alice", Receiver: "Bob"},
		{Giver: "Bob", Receiver: "Carol"},
	}}

	k.CreateMessagesForGivers(path, dir)

	assertFileContents(t, path, "Hi Alice, buy for Bob")
	assertFileContents(t, filepath.Join(dir, "Bob.txt"), "Hi Bob, buy for Carol")

	// The next batch should pick up a new template at the same path.
	if err := os.WriteFile(path, []byte("For {{.Receiver}}"), 0o600); err != nil {
		t.Fatal(err)
	}
	k.CreateMessagesForGivers(path, dir)
	assertFileContents(t, path, "For Bob")
	assertFileContents(t, filepath.Join(dir, "Bob.txt"), "For Carol")
}

func TestCreateMessagesForGiversNoAssignments(t *testing.T) {
	dir := t.TempDir()
	// An empty batch must not try to open a template.
	New().CreateMessagesForGivers(filepath.Join(dir, "missing.txt"), dir)
}

func TestRenderMessage(t *testing.T) {
	tmpl := template.Must(template.New("t").Parse("{{.Giver}} -> {{.Receiver}}"))
	var buf bytes.Buffer
	if err := RenderMessage(&buf, tmpl, KringlerAssignment{Giver: "Alice", Receiver: "Bob"}); err != nil {
		t.Fatal(err)
	}
	if got, want := buf.String(), "Alice -> Bob"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestRenderMessageWriterError(t *testing.T) {
	tmpl := template.Must(template.New("t").Parse("Hi {{.Giver}}"))
	r, w := io.Pipe()
	r.Close()
	defer w.Close()

	if err := RenderMessage(w, tmpl, KringlerAssignment{Giver: "Alice"}); err != io.ErrClosedPipe {
		t.Errorf("got %v, want %v", err, io.ErrClosedPipe)
	}
}
