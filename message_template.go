package kringler

import (
	"io"
	"log"
	"os"
	"path/filepath"
	"text/template"
)

// Generate messages for all givers using the specified template.
func (k *Kringler) CreateMessagesForGivers(
	templateFilePath string, // The path to the template file
	outputDir string, // The directory where the output files will be saved
) {
	if len(k.Assignments) == 0 {
		return
	}

	tmpl := parseMessageTemplate(templateFilePath)
	for _, assignment := range k.Assignments {
		writeMessageFile(tmpl, assignment, outputDir)
	}
}

// Writes a message to the giver using the specified template.
func (k *Kringler) CreateMessageWithTemplate(
	assignment KringlerAssignment, // The assignment to use in the template
	templateFilePath string, // The path to the template file
	outputDir string, // The directory where the output file will be saved
) {
	tmpl := parseMessageTemplate(templateFilePath)
	writeMessageFile(tmpl, assignment, outputDir)
}

func parseMessageTemplate(templateFilePath string) *template.Template {
	tmpl, err := template.ParseFiles(templateFilePath)
	if err != nil {
		log.Fatalln("An error occurred while reading the template file:", err)
	}
	return tmpl
}

func writeMessageFile(tmpl *template.Template, assignment KringlerAssignment, outputDir string) {
	file, err := os.Create(filepath.Join(outputDir, assignment.Giver+".txt"))
	if err != nil {
		log.Fatalln("An error occurred while creating the message file:", err)
	}
	defer file.Close()

	if err := RenderMessage(file, tmpl, assignment); err != nil {
		log.Fatalln("An error occurred while writing the message:", err)
	}
}

// RenderMessage executes tmpl for one assignment and writes the message to w.
func RenderMessage(w io.Writer, tmpl *template.Template, assignment KringlerAssignment) error {
	return tmpl.Execute(w, assignment)
}
