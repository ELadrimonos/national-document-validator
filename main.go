package main

import (
	"fmt"
	"national-document-validator/validators"
	"national-document-validator/validators/es"
)

func main() {
	v := validators.NewValidator()
	v.Register("es", &es.ESValidator{})

	doc := "53892800M"
	err := v.Validate("es", doc)
	if err != nil {
		fmt.Printf("Document '%s' is invalid: %v\n", doc, err)
	} else {
		fmt.Printf("Document '%s' is valid.\n", doc)
	}

	maskedDoc, err := v.Mask("es", doc)
	if err != nil {
		fmt.Printf("Could not mask document: %v\n", err)
	} else {
		fmt.Printf("Masked document: %s\n", maskedDoc)
	}

	docType, err := v.GetType("es", doc)
	if err != nil {
		fmt.Printf("Could not get document type: %v\n", err)
	} else {
		fmt.Printf("Document type: %s\n", docType)
	}

	info, err := v.ExtractInfo("es", doc)
	if err != nil {
		fmt.Printf("Could not extract info: %v\n", err)
	} else {
		fmt.Printf("Extracted info: %v\n", info)
	}

	generatedDoc, err := v.Generate("es")
	if err != nil {
		fmt.Printf("Could not generate document: %v\n", err)
	} else {
		fmt.Printf("Generated document: %s\n", generatedDoc)
	}
}
