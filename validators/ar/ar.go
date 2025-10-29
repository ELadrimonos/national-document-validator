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

// DNI is a type for Argentinian National Identity Document.
type DNI string

// ARValidator is the validator for Argentinian documents.
type ARValidator struct{}

// IsValid checks if the document is a valid Argentinian DNI.
func (v *ARValidator) IsValid(doc string) error {
	return DNI(doc).IsValid()
}

// IsFormatValid checks if the document format is valid before normalization.
func (v *ARValidator) IsFormatValid(doc string) error {
	if !regexp.MustCompile(`^[\d\s.]+$`).MatchString(doc) {
		return ErrInvalidFormat
	}
	clean := v.Normalize(doc)
	if len(clean) != 8 {
		return ErrInvalidFormat
	}
	return nil
}

// CalculateChecksum for Argentinian DNI (it has no checksum).
func (v *ARValidator) CalculateChecksum(doc string) (string, error) {
	return "", nil // No checksum
}

// Normalize normalizes the DNI to a standard format.
func (v *ARValidator) Normalize(doc string) string {
	return string(DNI(doc).Normalize())
}

// Mask masks the DNI for privacy.
func (v *ARValidator) Mask(doc string) string {
	return DNI(doc).Mask()
}

// GetType returns the type of the document.
func (v *ARValidator) GetType(_ string) string {
	return "DNI"
}

// ExtractInfo extracts available information from the DNI number.
func (v *ARValidator) ExtractInfo(doc string) (map[string]interface{}, error) {
	d := DNI(doc)
	if err := d.IsValid(); err != nil {
		return nil, err
	}
	clean := d.Normalize()
	info := make(map[string]interface{})
	info["number"] = string(clean)
	info["type"] = v.GetType(doc)

	num, _ := strconv.Atoi(string(clean))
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

// Generate creates a random valid DNI.
func (v *ARValidator) Generate() (string, error) {
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	num := r.Intn(90000000) + 10000000 // 8 digits
	dni := fmt.Sprintf("%08d", num)
	return fmt.Sprintf("%s.%s.%s", dni[:2], dni[2:5], dni[5:]), nil
}

// --- Methods on DNI type ---

// IsValid checks if the DNI has a valid format.
func (d DNI) IsValid() error {
	clean := d.Normalize()
	if len(clean) != 8 {
		return ErrInvalidFormat
	}
	if !regexp.MustCompile(`^\d{8}$`).MatchString(string(clean)) {
		return ErrInvalidFormat
	}
	return nil
}

// Normalize standardizes the DNI to 8 digits with no separators.
func (d DNI) Normalize() DNI {
	clean := strings.ReplaceAll(strings.ReplaceAll(string(d), ".", ""), " ", "")
	if len(clean) == 7 {
		clean = "0" + clean
	}
	return DNI(clean)
}

// Mask masks the DNI for privacy.
func (d DNI) Mask() string {
	clean := d.Normalize()
	if len(clean) <= 4 {
		return strings.Repeat("*", len(string(clean)))
	}
	return strings.Repeat("*", len(string(clean))-4) + string(clean[len(string(clean))-4:])
}
