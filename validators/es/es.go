package es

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
	ErrInvalidFormat = errors.New("invalid DNI/NIE format")
	ErrInvalidLetter = errors.New("invalid DNI/NIE control letter")
)

// DNI is a type for Spanish National Identity Document.
type DNI string

// ESValidator is the validator for Spanish documents.
type ESValidator struct{}

// IsValid checks if the document is a valid DNI or NIE.
func (v *ESValidator) IsValid(doc string) error {
	return DNI(doc).IsValid()
}

// IsFormatValid checks if the document format is valid.
func (v *ESValidator) IsFormatValid(doc string) error {
	dniStr := strings.ToUpper(doc)
	regexDNI := regexp.MustCompile(`^[0-9]{8}[A-Za-z]$`)
	regexNIE := regexp.MustCompile(`^[XYZ][0-9]{7}[A-Za-z]$`)

	if !regexDNI.MatchString(dniStr) && !regexNIE.MatchString(dniStr) {
		return ErrInvalidFormat
	}
	return nil
}

// CalculateChecksum calculates the control letter of the DNI or NIE.
func (v *ESValidator) CalculateChecksum(doc string) (string, error) {
	letter := DNI(doc).GetLetter()
	if letter == "" {
		return "", ErrInvalidFormat
	}
	return letter, nil
}

// Normalize normalizes the DNI to a standard format.
func (v *ESValidator) Normalize(doc string) string {
	return string(DNI(doc).Normalize())
}

// Mask masks the DNI for privacy.
func (v *ESValidator) Mask(doc string) string {
	return DNI(doc).Mask()
}

// GetType returns the type of the document, either "DNI" or "NIE".
func (v *ESValidator) GetType(doc string) string {
	if DNI(doc).IsNIE() {
		return "NIE"
	}
	return "DNI"
}

// ExtractInfo extracts information from the document.
// For Spanish DNI/NIE, no information like date of birth is encoded.
// This method extracts the number and control letter.
func (v *ESValidator) ExtractInfo(doc string) (map[string]interface{}, error) {
	d := DNI(doc).Normalize()
	if err := d.IsValid(); err != nil {
		return nil, err
	}

	info := make(map[string]interface{})
	info["number"] = d.GetNumber()
	info["letter"] = string(d[len(d)-1])
	info["type"] = v.GetType(doc)

	return info, nil
}

// Generate creates a random valid DNI.
// Note: This generates a DNI, not a NIE.
func (v *ESValidator) Generate() (string, error) {
	rand.Seed(time.Now().UnixNano())
	// Generate a random 8-digit number
	num := rand.Intn(100000000)
	numStr := fmt.Sprintf("%08d", num)

	// Calculate the letter
	letter, err := v.CalculateChecksum(numStr)
	if err != nil {
		return "", err
	}

	return numStr + letter, nil
}

// GetLetter calculates the control letter for the DNI or NIE number.
func (d DNI) GetLetter() string {
	dniStr := strings.ToUpper(string(d.Normalize()))

	// If it's a NIE, convert the initial letter to a number
	if d.IsNIE() {
		replacement := map[rune]rune{'X': '0', 'Y': '1', 'Z': '2'}
		firstChar := rune(dniStr[0])
		if newChar, ok := replacement[firstChar]; ok {
			dniStr = string(newChar) + dniStr[1:]
		}
	}

	// Regex to extract the 8 digits
	regex := regexp.MustCompile(`^[0-9]{8}`)
	if !regex.MatchString(dniStr) {
		return ""
	}

	// Extract the first 8 digits
	numero := dniStr[:8]
	num, err := strconv.Atoi(numero)
	if err != nil {
		return ""
	}

	// Valid letters table based on the remainder of dividing the number by 23
	letrasValidas := "TRWAGMYFPDXBNJZSQVHLCKE"
	return string(letrasValidas[num%23])
}

// IsValid validates both DNI and NIE.
func (d DNI) IsValid() error {
	dniStr := string(d.Normalize())
	// Validate format: DNI (8 digits + letter) or NIE (X/Y/Z + 7 digits + letter)
	regexDNI := regexp.MustCompile(`^[0-9]{8}[A-Za-z]$`)
	regexNIE := regexp.MustCompile(`^[XYZ][0-9]{7}[A-Za-z]$`)

	if !regexDNI.MatchString(dniStr) && !regexNIE.MatchString(dniStr) {
		return ErrInvalidFormat
	}

	// Extract the provided letter
	letraProporcionada := string(dniStr[len(dniStr)-1])

	// Get the expected letter
	letraEsperada := d.GetLetter()

	// Compare the letters
	if letraEsperada != letraProporcionada {
		return ErrInvalidLetter
	}
	return nil
}

// IsNIE checks if it is a NIE (Foreigner Identity Number) instead of a DNI.
// NIEs start with X, Y, or Z, followed by 7 digits and a letter.
func (d DNI) IsNIE() bool {
	regex := regexp.MustCompile(`^[XYZ][0-9]{7}[A-Za-z]$`)
	return regex.MatchString(strings.ToUpper(string(d.Normalize())))
}

// Normalize standardizes the DNI to uppercase, without spaces or hyphens.
func (d DNI) Normalize() DNI {
	dniStr := string(d)
	// Remove spaces, hyphens, and other special characters
	dniStr = strings.ReplaceAll(dniStr, " ", "")
	dniStr = strings.ReplaceAll(dniStr, "-", "")
	dniStr = strings.ToUpper(dniStr)
	return DNI(dniStr)
}

// GetNumber returns only the numerical part of the DNI (8 digits or 7 for NIE).
func (d DNI) GetNumber() string {
	dniStr := string(d.Normalize())

	if d.IsNIE() {
		regex := regexp.MustCompile(`^[XYZ]([0-9]{7})`)
		matches := regex.FindStringSubmatch(dniStr)
		if len(matches) > 1 {
			return matches[1]
		}
		return ""
	}

	regex := regexp.MustCompile(`^[0-9]{8}`)
	if regex.MatchString(dniStr) {
		return dniStr[:8]
	}
	return ""
}

// Mask masks the DNI to show only the last 3 digits and the letter.
// Useful for logs, user interfaces, GDPR/LOPD compliance.
// Example: "12345678Z" -> "*****678Z"
// NIE Example: "X1234567L" -> "X****567L"
func (d DNI) Mask() string {
	dniStr := string(d.Normalize())
	if DNI(dniStr).IsValid() != nil {
		return "***INVALID***"
	}

	// For NIE: show X/Y/Z + asterisks + last 4 characters
	if DNI(dniStr).IsNIE() {
		return string(dniStr[0]) + "****" + dniStr[5:]
	}

	// For DNI: asterisks + last 4 characters
	return "*****" + dniStr[5:]
}

// Compare compares two DNIs after normalizing them.
// Useful for searches and deduplication.
func (d DNI) Compare(other DNI) bool {
	return d.Normalize() == other.Normalize()
}
