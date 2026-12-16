package kringler

import (
	"fmt"
	"os"
	"strings"
)

// NewFromFile creates a Kringler from newline-separated names in filePath.
func NewFromFile(filePath string) (*Kringler, error) {
	kringler := New()
	if _, err := kringler.ReadKringlersFromFile(filePath); err != nil {
		return nil, err
	}
	return kringler, nil
}

// ReadKringlersFromFile adds one name per non-blank line, trimming surrounding whitespace.
//
// If the file cannot be read, an error is returned and the kringlers list is left unchanged.
func (k *Kringler) ReadKringlersFromFile(filePath string) ([]string, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("reading kringlers file: %w", err)
	}
	for _, line := range strings.Split(string(data), "\n") {
		if kringler := strings.TrimSpace(line); kringler != "" {
			k.AddKringler(kringler)
		}
	}
	return k.Kringlers, nil
}
