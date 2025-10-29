package ar

import (
	"errors"
	"fmt"
	"math/rand"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var (
	ErrInvalidFormat = errors.New("invalid AR DNI format")
)

// ARValidator is the validator for Argentinian documents.
type ARValidator struct{}

// IsValid checks if the document is a valid Argentinian DNI.
func (v *ARValidator) IsValid(doc string) error {
	clean := v.Normalize(doc)
	// After normalization, the DNI must be 8 digits long.
	if len(clean) != 8 {
		return ErrInvalidFormat
	}
	// It must contain only digits.
	if !regexp.MustCompile(`^\d{8}$`).MatchString(clean) {
		return ErrInvalidFormat
	}
	// Argentinian DNI has no checksum digit, so only format is validated.
	return nil
}

// IsFormatValid checks if the document format is valid before normalization.
// It allows for numbers with 7 or 8 digits, optionally separated by dots or spaces.
func (v *ARValidator) IsFormatValid(doc string) error {
	// Check for allowed characters (digits, dots, spaces).
	if !regexp.MustCompile(`^[\d\s.]+$`).MatchString(doc) {
		return ErrInvalidFormat
	}
	// After normalization, it should be 8 digits.
	clean := v.Normalize(doc)
	if len(clean) != 8 {
		return ErrInvalidFormat
	}
	return nil
}

// CalculateChecksum for Argentinian DNI.
// Argentinian DNI does not have a checksum letter.
func (v *ARValidator) CalculateChecksum(doc string) (string, error) {
	return "", nil // No checksum
}

// Normalize normalizes the DNI to a standard format (8 digits, no separators).
func (v *ARValidator) Normalize(doc string) string {
	// Remove dots and spaces
	clean := strings.ReplaceAll(strings.ReplaceAll(doc, ".", ""), " ", "")

	// If it has 7 digits, pad with a leading zero.
	if len(clean) == 7 {
		clean = "0" + clean
	}
	return clean
}

// Mask masks the DNI for privacy, showing only the last 4 digits.
func (v *ARValidator) Mask(doc string) string {
	clean := v.Normalize(doc)
	if len(clean) <= 4 {
		return strings.Repeat("*", len(clean))
	}
	return strings.Repeat("*", len(clean)-4) + clean[len(clean)-4:]
}

// GetType returns the type of the document. For Argentina, it's always "DNI".
func (v *ARValidator) GetType(_ string) string {
	return "DNI"
}

// ExtractInfo extracts available information from the DNI number.
// For Argentinian DNI, the number is sequential and can be used to estimate
// the birth period of the person.
func (v *ARValidator) ExtractInfo(doc string) (map[string]interface{}, error) {
	if err := v.IsValid(doc); err != nil {
		return nil, err
	}
	clean := v.Normalize(doc)
	info := make(map[string]interface{})
	info["number"] = clean
	info["type"] = v.GetType(doc)

	// Estimate approximate birth year based on the number
	num, _ := strconv.Atoi(clean)
	switch {
	case num < 10000000:
		info["approx_birth_period"] = "Before 1970"
	case num < 20000000:
		info["approx_birth_period"] = "1970-1980"
	case num < 30000000:
		info["approx_birth_period"] = "1980-1995"
	case num < 40000000:
		info["approx_birth_period"] = "1995-2010"
	default:
		info["approx_birth_period"] = "After 2010"
	}

	return info, nil
}

// Generate creates a random valid DNI (8 digits) formatted with dots.
func (v *ARValidator) Generate() (string, error) {
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	num := r.Intn(90000000) + 10000000 // 8 digits
	dni := fmt.Sprintf("%08d", num)
	// Format with dots: XX.XXX.XXX
	return fmt.Sprintf("%s.%s.%s", dni[:2], dni[2:5], dni[5:]), nil
}
