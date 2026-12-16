package kringler

import (
	"fmt"
	"os"
	"path/filepath"
	"text/template"
)

// Generate messages for all givers using the specified template.
//
// Stops at, and returns, the first error encountered.
func (k *Kringler) CreateMessagesForGivers(
	templateFilePath string, // The path to the template file
	outputDir string, // The directory where the output files will be saved
) error {
	for _, assignment := range k.Assignments {
		if err := k.CreateMessageWithTemplate(assignment, templateFilePath, outputDir); err != nil {
			return err
		}
	}
	return nil
}

// Writes a message to the giver using the specified template.
func (k *Kringler) CreateMessageWithTemplate(
	assignment KringlerAssignment, // The assignment to use in the template
	templateFilePath string, // The path to the template file
	outputDir string, // The directory where the output file will be saved
) error {
	tmpl, err := template.ParseFiles(templateFilePath)
	if err != nil {
		return fmt.Errorf("reading template file: %w", err)
	}

	file, err := os.Create(filepath.Join(outputDir, assignment.Giver+".txt"))
	if err != nil {
		return fmt.Errorf("creating message file for %q: %w", assignment.Giver, err)
	}
	defer file.Close()

	if err := tmpl.Execute(file, assignment); err != nil {
		return fmt.Errorf("writing message for %q: %w", assignment.Giver, err)
	}
	return nil
}
