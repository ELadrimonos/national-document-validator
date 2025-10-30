package ar

import (
	"regexp"
	"testing"
)

func TestARValidator_IsValid(t *testing.T) {
	v := &ARValidator{}
	tests := []struct {
		name    string
		doc     string
		wantErr bool
	}{
		{"Valid DNI", "40123456", false},
		{"Valid DNI with dots", "40.123.456", false},
		{"Valid DNI with 7 digits", "7.123.456", false},
		{"Invalid DNI too long", "140123456", true},
		{"Invalid DNI too short", "123456", true},
		{"Invalid format with letters", "4012345A", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := v.IsValid(tt.doc); (err != nil) != tt.wantErr {
				t.Errorf("IsValid() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestARValidator_IsFormatValid(t *testing.T) {
	v := &ARValidator{}
	tests := []struct {
		name    string
		doc     string
		wantErr bool
	}{
		{"Valid DNI", "40.123.456", false},
		{"Valid DNI no dots", "40123456", false},
		{"Invalid format with letters", "40.123.45A", true},
		{"Invalid format with symbols", "40-123-456", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := v.IsFormatValid(tt.doc); (err != nil) != tt.wantErr {
				t.Errorf("IsFormatValid() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestARValidator_Normalize(t *testing.T) {
	v := &ARValidator{}
	tests := []struct {
		name string
		doc  string
		want string
	}{
		{"DNI with dots", "40.123.456", "40123456"},
		{"DNI with spaces", "40 123 456", "40123456"},
		{"DNI with 7 digits", "7.123.456", "07123456"},
		{"Clean DNI", "40123456", "40123456"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := v.Normalize(tt.doc); got != tt.want {
				t.Errorf("Normalize() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestARValidator_Mask(t *testing.T) {
	v := &ARValidator{}
	tests := []struct {
		name string
		doc  string
		want string
	}{
		{"DNI 8 digits", "40123456", "****3456"},
		{"DNI 7 digits", "7123456", "****3456"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := v.Mask(tt.doc); got != tt.want {
				t.Errorf("Mask() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestARValidator_Generate(t *testing.T) {
	v := &ARValidator{}
	doc, err := v.Generate()
	if err != nil {
		t.Fatalf("Generate() error = %v", err)
	}

	if err := v.IsValid(doc); err != nil {
		t.Errorf("Generated document '%s' is invalid: %v", doc, err)
	}

	// Check format (xx.xxx.xxx)
	match, _ := regexp.MatchString(`^\d{2}\.\d{3}\.\d{3}$`, doc)
	if !match {
		t.Errorf("Generated document '%s' has an invalid format", doc)
	}
}
