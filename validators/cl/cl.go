package cl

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
	ErrInvalidFormat    = errors.New("invalid CL RUT format")
	ErrInvalidChecksum  = errors.New("invalid CL RUT checksum")
	generationSequences = []int{2, 3, 4, 5, 6, 7}
)

// RUT is a type for Chilean National Identity Document.
type RUT string

// CLValidator is the validator for Chilean documents.
type CLValidator struct{}

// IsValid checks if the document is a valid Chilean RUT.
func (v *CLValidator) IsValid(doc string) error {
	return RUT(doc).IsValid()
}

// IsFormatValid checks if the document format is valid before normalization.
func (v *CLValidator) IsFormatValid(doc string) error {
	if !regexp.MustCompile(`^[\d.\-kK]+$`).MatchString(doc) {
		return ErrInvalidFormat
	}
	if strings.Count(doc, "-") > 1 {
		return ErrInvalidFormat
	}
	clean := v.Normalize(doc)
	if len(clean) < 2 {
		return ErrInvalidFormat
	}
	return nil
}

// CalculateChecksum calculates the checksum digit for a Chilean RUT.
func (v *CLValidator) CalculateChecksum(number string) (string, error) {
	if !regexp.MustCompile(`^\d+$`).MatchString(number) {
		return "", ErrInvalidFormat
	}

	var sum int
	var multiplier = 2
	for i := len(number) - 1; i >= 0; i-- {
		digit, err := strconv.Atoi(string(number[i]))
		if err != nil {
			return "", err // Should not happen due to regex
		}
		sum += digit * multiplier
		multiplier++
		if multiplier > 7 {
			multiplier = 2
		}
	}

	remainder := sum % 11
	checksum := 11 - remainder
	switch checksum {
	case 11:
		return "0", nil
	case 10:
		return "K", nil
	default:
		return strconv.Itoa(checksum), nil
	}
}

// Normalize normalizes the RUT to a standard format (digits and checksum only).
func (v *CLValidator) Normalize(doc string) string {
	return string(RUT(doc).Normalize())
}

// Mask masks the RUT for privacy.
func (v *CLValidator) Mask(doc string) string {
	return RUT(doc).Mask()
}

// GetType returns the type of the document.
func (v *CLValidator) GetType(_ string) string {
	return "RUT"
}

// ExtractInfo extracts available information from the RUT number.
func (v *CLValidator) ExtractInfo(doc string) (map[string]interface{}, error) {
	r := RUT(doc)
	if err := r.IsValid(); err != nil {
		return nil, err
	}
	clean := r.Normalize()
	info := make(map[string]interface{})
	info["number"] = string(clean[:len(clean)-1])
	info["checksum"] = string(clean[len(clean)-1])
	info["type"] = v.GetType(doc)
	return info, nil
}

// Generate creates a random valid RUT.
func (v *CLValidator) Generate() (string, error) {
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	// Generate a 7 or 8-digit number
	length := 7 + r.Intn(2)
	number := ""
	for i := 0; i < length; i++ {
		number += strconv.Itoa(r.Intn(10))
	}

	checksum, err := v.CalculateChecksum(number)
	if err != nil {
		return "", err
	}

	// Format it nicely with dots
	formattedNumber := ""
	tempNumber := number
	for len(tempNumber) > 3 {
		formattedNumber = "." + tempNumber[len(tempNumber)-3:] + formattedNumber
		tempNumber = tempNumber[:len(tempNumber)-3]
	}
	formattedNumber = tempNumber + formattedNumber

	return fmt.Sprintf("%s-%s", formattedNumber, checksum), nil
}

// --- Methods on RUT type ---

// IsValid checks if the RUT has a valid format and checksum.
func (r RUT) IsValid() error {
	clean := r.Normalize()
	if len(clean) < 2 {
		return ErrInvalidFormat
	}

	number := string(clean[:len(clean)-1])
	verifier := string(clean[len(clean)-1])

	v := &CLValidator{}
	expectedVerifier, err := v.CalculateChecksum(number)
	if err != nil {
		return err
	}

	if !strings.EqualFold(verifier, expectedVerifier) {
		return ErrInvalidChecksum
	}

	return nil
}

// Normalize standardizes the RUT to digits and uppercase checksum with no separators.
func (r RUT) Normalize() RUT {
	clean := strings.ToUpper(string(r))
	clean = strings.ReplaceAll(clean, ".", "")
	clean = strings.ReplaceAll(clean, "-", "")
	return RUT(clean)
}

// Mask masks the RUT for privacy.
func (r RUT) Mask() string {
	clean := r.Normalize()
	if len(clean) <= 4 {
		return strings.Repeat("*", len(string(clean)))
	}
	return strings.Repeat("*", len(string(clean))-4) + string(clean[len(string(clean))-4:])
}
