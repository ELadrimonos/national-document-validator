package es

import (
	"regexp"
	"testing"
)

func TestESValidator_IsValid(t *testing.T) {
	v := &ESValidator{}
	tests := []struct {
		name    string
		doc     string
		wantErr bool
	}{
		{"Valid DNI", "53892800M", false},
		{"Valid DNI with dots", "53.892.800-M", false},
		{"Valid NIE", "X1234567L", false},
		{"Invalid DNI letter", "53892800A", true},
		{"Invalid NIE letter", "X1234567A", true},
		{"Invalid format", "12345", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := v.IsValid(tt.doc); (err != nil) != tt.wantErr {
				t.Errorf("IsValid() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestESValidator_IsFormatValid(t *testing.T) {
	v := &ESValidator{}
	tests := []struct {
		name    string
		doc     string
		wantErr bool
	}{
		{"Valid DNI", "53892800M", false},
		{"Valid NIE", "X1234567L", false},
		{"Invalid format short", "12345", true},
		{"Invalid format with symbols", "1234567A-", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := v.IsFormatValid(tt.doc); (err != nil) != tt.wantErr {
				t.Errorf("IsFormatValid() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestESValidator_Normalize(t *testing.T) {
	v := &ESValidator{}
	tests := []struct {
		name string
		doc  string
		want string
	}{
		{"DNI with dots and hyphen", "53.892.800-M", "53892800M"},
		{"NIE with lowercase", "x1234567l", "X1234567L"},
		{"Clean DNI", "12345678A", "12345678A"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := v.Normalize(tt.doc); got != tt.want {
				t.Errorf("Normalize() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestESValidator_Mask(t *testing.T) {
	v := &ESValidator{}
	tests := []struct {
		name string
		doc  string
		want string
	}{
		{"DNI", "53892800M", "*****800M"},
		{"NIE", "X1234567L", "X****567L"},
		{"Invalid DNI", "12345", "***INVALID***"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := v.Mask(tt.doc); got != tt.want {
				t.Errorf("Mask() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestESValidator_Generate(t *testing.T) {
	v := &ESValidator{}
	doc, err := v.Generate()
	if err != nil {
		t.Fatalf("Generate() error = %v", err)
	}

	if err := v.IsValid(doc); err != nil {
		t.Errorf("Generated document '%s' is invalid: %v", doc, err)
	}

	// Check format (8 digits + 1 letter)
	match, _ := regexp.MatchString(`^\d{8}[A-Z]$`, doc)
	if !match {
		t.Errorf("Generated document '%s' has an invalid format", doc)
	}
}
