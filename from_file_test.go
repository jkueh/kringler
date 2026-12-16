package kringler

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestReadKringlersFromFile(t *testing.T) {
	for _, tt := range []struct {
		name  string
		input string
	}{
		{name: "LF with trailing newline", input: "Alice\nBob\n"},
		{name: "CRLF with padding and blank lines", input: "  Alice \r\n\r\n\t\r\n\tBob  "},
	} {
		t.Run(tt.name, func(t *testing.T) {
			file := filepath.Join(t.TempDir(), "kringlers.txt")
			if err := os.WriteFile(file, []byte(tt.input), 0600); err != nil {
				t.Fatal(err)
			}
			k, err := NewFromFile(file)
			if err != nil {
				t.Fatalf("NewFromFile() returned an error: %v", err)
			}
			got := k.Kringlers
			want := []string{"Alice", "Bob"}
			if !slices.Equal(got, want) {
				t.Errorf("kringlers = %q, want %q", got, want)
			}
		})
	}
}

func TestNewFromFileMissingFile(t *testing.T) {
	k, err := NewFromFile(filepath.Join(t.TempDir(), "missing.txt"))
	if !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("err = %v, want an error wrapping fs.ErrNotExist", err)
	}
	if k != nil {
		t.Errorf("expected a nil Kringler on error, got %+v", k)
	}
}

func TestReadKringlersFromFileMissingFileKeepsList(t *testing.T) {
	k := NewFromList([]string{"Alice"})
	got, err := k.ReadKringlersFromFile(filepath.Join(t.TempDir(), "missing.txt"))
	if !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("err = %v, want an error wrapping fs.ErrNotExist", err)
	}
	if got != nil {
		t.Errorf("expected nil kringlers on error, got %q", got)
	}
	if want := []string{"Alice"}; !slices.Equal(k.Kringlers, want) {
		t.Errorf("kringlers = %q, want %q", k.Kringlers, want)
	}
}
