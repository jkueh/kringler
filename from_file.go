package kringler

import (
	"log"
	"os"
	"strings"
)

// NewFromFile creates a Kringler from a file with one name per line.
func NewFromFile(filePath string) *Kringler {
	kringler := New()
	kringler.ReadKringlersFromFile(filePath)
	return kringler
}

// ReadKringlersFromFile appends the nonempty lines in a file to the list of names
// and returns the resulting list.
func (k *Kringler) ReadKringlersFromFile(filePath string) []string {
	data, err := os.ReadFile(filePath)
	if err != nil {
		log.Fatalln(err)
	}
	for _, kringler := range strings.Split(string(data), "\n") {
		if kringler == "" {
			continue
		}
		k.AddKringler(kringler)
	}
	return k.Kringlers
}
