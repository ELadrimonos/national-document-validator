package main

import (
	"fmt"
	"national-document-validator/validators"
	"national-document-validator/validators/ar"
	"national-document-validator/validators/es"
)

func main() {
	// --- Setup ---
	v := validators.NewValidator()

	// Register the validators you need
	v.Register("es", &es.ESValidator{})
	v.Register("ar", &ar.ARValidator{})

	// --- Spanish Validator Example ---
	fmt.Println("--- Spain (ES) ---")
	docES, _ := v.Generate("es")
	err := v.Validate("es", docES)
	if err != nil {
		fmt.Printf("Document '%s' is invalid: %v\n", docES, err)
	} else {
		fmt.Printf("Document '%s' is valid.\n", docES)
	}
	maskedDoc, err := v.Mask("es", docES)
	if err != nil {
		fmt.Printf("Could not mask document: %v\n", err)
	} else {
		fmt.Printf("Masked document: %s\n", maskedDoc)
	}

	// --- Argentinian Validator Example ---
	fmt.Println("\n--- Argentina (AR) ---")
	docAR, _ := v.Generate("ar")
	err = v.Validate("ar", docAR)
	if err != nil {
		fmt.Printf("Document '%s' is invalid: %v\n", docAR, err)
	} else {
		fmt.Printf("Document '%s' is valid.\n", docAR)
	}
	maskedDocAR, err := v.Mask("ar", docAR)
	if err != nil {
		fmt.Printf("Could not mask document: %v\n", err)
	} else {
		fmt.Printf("Masked document: %s\n", maskedDocAR)
	}

}
