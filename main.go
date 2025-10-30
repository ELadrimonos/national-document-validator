package main

import (
	"fmt"

	"github.com/ELadrimonos/national-document-validator/validators"
	"github.com/ELadrimonos/national-document-validator/validators/ar"
	"github.com/ELadrimonos/national-document-validator/validators/cl"
	"github.com/ELadrimonos/national-document-validator/validators/es"
)

func main() {
	// --- Setup ---
	v := validators.NewValidator()

	// Register the validators you need
	v.Register("es", &es.ESValidator{})
	v.Register("ar", &ar.ARValidator{})
	v.Register("cl", &cl.CLValidator{})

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

	// --- Chilean Validator Example ---
	fmt.Println("\n--- Chile (CL) ---")
	docCL, _ := v.Generate("cl")
	err = v.Validate("cl", docCL)
	if err != nil {
		fmt.Printf("Document '%s' is invalid: %v\n", docCL, err)
	} else {
		fmt.Printf("Document '%s' is valid.\n", docCL)
	}
	maskedDocCL, err := v.Mask("cl", docCL)
	if err != nil {
		fmt.Printf("Could not mask document: %v\n", err)
	} else {
		fmt.Printf("Masked document: %s\n", maskedDocCL)
	}

	// --- Comparison Example ---
	fmt.Println("\n--- Comparison Example (ES) ---")
	doc1 := "53.892.800-M"
	doc2 := "53892800M"
	areEqual, err := v.Compare("es", doc1, doc2)
	if err != nil {
		fmt.Printf("Could not compare documents: %v\n", err)
	} else if areEqual {
		fmt.Printf("Documents '%s' and '%s' are equal.\n", doc1, doc2)
	} else {
		fmt.Printf("Documents '%s' and '%s' are different.\n", doc1, doc2)
	}

}
