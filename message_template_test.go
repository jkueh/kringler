package kringler

import (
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
	k.CreateMessageWithTemplate(KringlerAssignment{Giver: "A", Receiver: "B"}, templatePath, outputDir)

	assertFileContents(t, filepath.Join(outputDir, "A.txt"), "Hi A, buy for B")
}

func TestCreateMessagesForGivers(t *testing.T) {
	templatePath := writeTestTemplate(t, t.TempDir())
	outputDir := t.TempDir()

	k := NewFromList([]string{"Alice", "Bob", "Carol"})
	k.CreateLinearAssignments()
	k.CreateMessagesForGivers(templatePath, outputDir)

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
