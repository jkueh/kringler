package kringler

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

const testTemplate = "Hi {{ .Giver }}, buy for {{ .Receiver }}"

// writeTestTemplate writes testTemplate to a file in dir and returns its path.
func writeTestTemplate(t *testing.T, dir string) string {
	t.Helper()
	templatePath := filepath.Join(dir, "template.txt")
	if err := os.WriteFile(templatePath, []byte(testTemplate), 0o644); err != nil {
		t.Fatalf("writing template file: %v", err)
	}
	return templatePath
}

// assertFileContents fails the test if the file at path does not contain exactly want.
func assertFileContents(t *testing.T, path, want string) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading output file %s: %v", path, err)
	}
	if string(got) != want {
		t.Errorf("unexpected contents in %s:\ngot:  %q\nwant: %q", path, got, want)
	}
}

func TestCreateMessageWithTemplate(t *testing.T) {
	templatePath := writeTestTemplate(t, t.TempDir())
	outputDir := t.TempDir()

	k := New()
	if err := k.CreateMessageWithTemplate(KringlerAssignment{Giver: "A", Receiver: "B"}, templatePath, outputDir); err != nil {
		t.Fatalf("CreateMessageWithTemplate() returned an error: %v", err)
	}

	assertFileContents(t, filepath.Join(outputDir, "A.txt"), "Hi A, buy for B")
}

func TestCreateMessagesForGivers(t *testing.T) {
	templatePath := writeTestTemplate(t, t.TempDir())
	outputDir := t.TempDir()

	k := NewFromList([]string{"Alice", "Bob", "Carol"})
	mustCreateLinearAssignments(t, k)
	if err := k.CreateMessagesForGivers(templatePath, outputDir); err != nil {
		t.Fatalf("CreateMessagesForGivers() returned an error: %v", err)
	}

	want := map[string]string{
		"Alice.txt": "Hi Alice, buy for Bob",
		"Bob.txt":   "Hi Bob, buy for Carol",
		"Carol.txt": "Hi Carol, buy for Alice",
	}
	for name, contents := range want {
		assertFileContents(t, filepath.Join(outputDir, name), contents)
	}

	entries, err := os.ReadDir(outputDir)
	if err != nil {
		t.Fatalf("reading output dir: %v", err)
	}
	if len(entries) != len(want) {
		t.Errorf("expected %d files in output dir, got %d", len(want), len(entries))
	}
}

func TestCreateMessageWithTemplateErrors(t *testing.T) {
	assignment := KringlerAssignment{Giver: "A", Receiver: "B"}

	t.Run("missing template file", func(t *testing.T) {
		err := New().CreateMessageWithTemplate(assignment, filepath.Join(t.TempDir(), "missing.txt"), t.TempDir())
		if !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("err = %v, want an error wrapping fs.ErrNotExist", err)
		}
	})

	t.Run("template parse error", func(t *testing.T) {
		templatePath := filepath.Join(t.TempDir(), "template.txt")
		if err := os.WriteFile(templatePath, []byte("Hi {{ .Giver "), 0o644); err != nil {
			t.Fatalf("writing template file: %v", err)
		}
		if err := New().CreateMessageWithTemplate(assignment, templatePath, t.TempDir()); err == nil {
			t.Error("expected an error for an unparseable template, got nil")
		}
	})

	t.Run("template execution error", func(t *testing.T) {
		templatePath := filepath.Join(t.TempDir(), "template.txt")
		if err := os.WriteFile(templatePath, []byte("Hi {{ .NoSuchField }}"), 0o644); err != nil {
			t.Fatalf("writing template file: %v", err)
		}
		if err := New().CreateMessageWithTemplate(assignment, templatePath, t.TempDir()); err == nil {
			t.Error("expected an error for a template referencing a missing field, got nil")
		}
	})

	t.Run("unwritable output dir", func(t *testing.T) {
		templatePath := writeTestTemplate(t, t.TempDir())
		outputDir := filepath.Join(t.TempDir(), "missing")
		err := New().CreateMessageWithTemplate(assignment, templatePath, outputDir)
		if !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("err = %v, want an error wrapping fs.ErrNotExist", err)
		}
	})
}

func TestCreateMessagesForGiversReturnsError(t *testing.T) {
	k := NewFromList([]string{"Alice", "Bob"})
	mustCreateLinearAssignments(t, k)

	err := k.CreateMessagesForGivers(filepath.Join(t.TempDir(), "missing.txt"), t.TempDir())
	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("err = %v, want an error wrapping fs.ErrNotExist", err)
	}
}
