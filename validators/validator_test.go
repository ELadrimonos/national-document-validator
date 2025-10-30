package validators

import (
	"testing"

	"github.com/ELadrimonos/national-document-validator/validators/ar"
	"github.com/ELadrimonos/national-document-validator/validators/cl"
	"github.com/ELadrimonos/national-document-validator/validators/es"
)

func TestValidator_Validate(t *testing.T) {
	v := NewValidator()
	v.Register("es", &es.ESValidator{})
	v.Register("ar", &ar.ARValidator{})
	v.Register("cl", &cl.CLValidator{})

	tests := []struct {
		name        string
		countryCode string
		doc         string
		wantErr     bool
	}{
		{"Valid ES DNI", "es", "53892800M", false},
		{"Invalid ES DNI", "es", "53892800A", true},
		{"Valid AR DNI", "ar", "40123456", false},
		{"Valid AR DNI 7 digits", "ar", "4012345", false},
		{"Invalid AR DNI too short", "ar", "401234", true},
		{"Valid CL RUT", "cl", "19815399-0", false},
		{"Invalid CL RUT", "cl", "19815399-5", true},
		{"Unsupported Country", "us", "123456789", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := v.Validate(tt.countryCode, tt.doc); (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidator_Compare(t *testing.T) {
	v := NewValidator()
	v.Register("es", &es.ESValidator{})

	tests := []struct {
		name        string
		countryCode string
		doc1        string
		doc2        string
		want        bool
		wantErr     bool
	}{
		{"Equal ES DNI", "es", "53.892.800-M", "53892800M", true, false},
		{"Different ES DNI", "es", "53892800M", "53892801A", false, false},
		{"Unsupported Country", "us", "123", "123", false, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := v.Compare(tt.countryCode, tt.doc1, tt.doc2)
			if (err != nil) != tt.wantErr {
				t.Errorf("Compare() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("Compare() = %v, want %v", got, tt.want)
			}
		})
	}
}
