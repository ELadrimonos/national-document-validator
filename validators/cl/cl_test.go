package cl

import (
	"regexp"
	"strings"
	"testing"
)

func TestCLValidator_IsValid(t *testing.T) {
	v := &CLValidator{}
	tests := []struct {
		name    string
		doc     string
		wantErr bool
	}{
		{"Valid RUT", "19815399-0", false},
		{"Valid RUT with dots", "19.815.399-0", false},
		{"Valid RUT with K", "7618281-7", false},
		{"Invalid RUT checksum", "19815399-5", true},
		{"Invalid RUT format", "198153994", true},
		{"Invalid format with letters", "1981539A-4", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := v.IsValid(tt.doc); (err != nil) != tt.wantErr {
				t.Errorf("IsValid() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestCLValidator_IsFormatValid(t *testing.T) {
	v := &CLValidator{}
	tests := []struct {
		name    string
		doc     string
		wantErr bool
	}{
		{"Valid RUT", "19.815.399-4", false},
		{"Valid RUT no dots", "19815399-4", false},
		{"Invalid format with letters", "19.815.39A-4", true},
		{"Invalid format with extra symbols", "19.815.399-4-", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := v.IsFormatValid(tt.doc); (err != nil) != tt.wantErr {
				t.Errorf("IsFormatValid() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestCLValidator_Normalize(t *testing.T) {
	v := &CLValidator{}
	tests := []struct {
		name string
		doc  string
		want string
	}{
		{"RUT with dots and hyphen", "19.815.399-4", "198153994"},
		{"RUT with K", "76.182.81-K", "7618281K"},
		{"Clean RUT", "198153994", "198153994"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := v.Normalize(tt.doc); got != tt.want {
				t.Errorf("Normalize() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCLValidator_Mask(t *testing.T) {
	v := &CLValidator{}
	tests := []struct {
		name string
		doc  string
		want string
	}{
		{"RUT", "19815399-0", "*****3990"},
		{"RUT with K", "7618281-7", "****2817"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := v.Mask(tt.doc); got != tt.want {
				t.Errorf("Mask() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCLValidator_Generate(t *testing.T) {
	v := &CLValidator{}
	doc, err := v.Generate()
	if err != nil {
		t.Fatalf("Generate() error = %v", err)
	}

	if err := v.IsValid(doc); err != nil {
		t.Errorf("Generated document '%s' is invalid: %v", doc, err)
	}

	// Check format (xx.xxx.xxx-Y)
	match, _ := regexp.MatchString(`^\d{1,2}(\.\d{3})*-[\dkK]$`, doc)
	if !match {
		t.Errorf("Generated document '%s' has an invalid format: %s", doc, v.Normalize(doc))
	}
}

func TestCLValidator_CalculateChecksum(t *testing.T) {
	v := &CLValidator{}
	tests := []struct {
		name   string
		number string
		want   string
	}{
		{"RUT 1", "19815399", "0"},
		{"RUT 2", "7618281", "7"},
		{"RUT 3", "11111111", "1"},
		{"RUT with 0", "20333444", "3"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := v.CalculateChecksum(tt.number)
			if err != nil {
				t.Fatalf("CalculateChecksum() error = %v", err)
			}
			if strings.ToUpper(got) != tt.want {
				t.Errorf("CalculateChecksum() = %v, want %v", got, tt.want)
			}
		})
	}
}
