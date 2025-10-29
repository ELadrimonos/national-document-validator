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
}

// Validator agrupa todos los validadores.
type Validator struct {
	validators map[string]DocumentValidator
}

func NewValidator() *Validator {
	v := &Validator{
		validators: make(map[string]DocumentValidator),
	}
	// Registrar los validadores específicos por país.
	// v.Register("es", &ESValidator{})
	// v.Register("ar", &ARValidator{})
	// ... otros países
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
