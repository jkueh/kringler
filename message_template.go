package kringler

import (
	"fmt"
	"log"
	"os"
	"path"
	"text/template"
)

// CreateMessagesForGivers renders one message per assignment into an existing
// output directory. Each file is named after its giver, with a .txt extension.
func (k *Kringler) CreateMessagesForGivers(
	templateFilePath string, // The path to the template file
	outputDir string, // The directory where the output files will be saved
) {
	for _, assignment := range k.Assignments {
		k.CreateMessageWithTemplate(assignment, templateFilePath, outputDir)
	}
}

// CreateMessageWithTemplate renders one assignment to <Giver>.txt in the
// existing output directory.
func (k *Kringler) CreateMessageWithTemplate(
	assignment KringlerAssignment, // The assignment to use in the template
	templateFilePath string, // The path to the template file
	outputDir string, // The directory where the output file will be saved
) {
	tmpl, err := template.ParseFiles(templateFilePath)
	if err != nil {
		log.Fatalln("An error occurred while reading the template file:", err)
	}

	file, err := os.Create(
		path.Join(outputDir, fmt.Sprintf("%s.txt", assignment.Giver)),
	)

	err = tmpl.Execute(file, assignment)
	if err != nil {
		log.Fatalln("An error occurred while writing the message:", err)
	}

	file.Close()
}
