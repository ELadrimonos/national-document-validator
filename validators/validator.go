package validators

import (
	"errors"
	"strings"
)

// DocumentValidator define la interfaz para la validación de documentos por país.
type DocumentValidator interface {
	IsValid(doc string) error
	IsFormatValid(doc string) error
	CalculateChecksum(doc string) (string, error)
	Normalize(doc string) string
	Mask(doc string) string

	GetType(doc string) string
	ExtractInfo(doc string) (map[string]interface{}, error)
	Generate() (string, error)
}

// Validator agrupa todos los validadores.
type Validator struct {
	validators map[string]DocumentValidator
}

func NewValidator() *Validator {
	v := &Validator{
		validators: make(map[string]DocumentValidator),
	}
	return v
}

func (v *Validator) Register(countryCode string, validator DocumentValidator) {
	v.validators[strings.ToLower(countryCode)] = validator
}

// Validate utiliza el código de país para seleccionar el validador correcto.
func (v *Validator) Validate(countryCode, doc string) error {
	validator, ok := v.validators[strings.ToLower(countryCode)]
	if !ok {
		return errors.New("country code not supported")
	}
	return validator.IsValid(doc)
}

// Mask utiliza el código de país para enmascarar el documento.
func (v *Validator) Mask(countryCode, doc string) (string, error) {
	validator, ok := v.validators[strings.ToLower(countryCode)]
	if !ok {
		return "", errors.New("country code not supported")
	}
	return validator.Mask(doc), nil
}

func (v *Validator) GetType(countryCode, doc string) (string, error) {
	validator, ok := v.validators[strings.ToLower(countryCode)]
	if !ok {
		return "", errors.New("country code not supported")
	}
	return validator.GetType(doc), nil
}

func (v *Validator) ExtractInfo(countryCode, doc string) (map[string]interface{}, error) {
	validator, ok := v.validators[strings.ToLower(countryCode)]
	if !ok {
		return nil, errors.New("country code not supported")
	}
	return validator.ExtractInfo(doc)
}

func (v *Validator) Generate(countryCode string) (string, error) {
	validator, ok := v.validators[strings.ToLower(countryCode)]
	if !ok {
		return "", errors.New("country code not supported")
	}
	return validator.Generate()
}

// Compare normaliza y compara dos documentos del mismo país.
func (v *Validator) Compare(countryCode, doc1, doc2 string) (bool, error) {
	validator, ok := v.validators[strings.ToLower(countryCode)]
	if !ok {
		return false, errors.New("country code not supported")
	}
	normalized1 := validator.Normalize(doc1)
	normalized2 := validator.Normalize(doc2)
	return normalized1 == normalized2, nil
}
