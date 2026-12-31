package vacancy

import (
	"testing"
)

func TestSameCompany(t *testing.T) {
	otherNames["exampleparent"] = "example"
	defer delete(otherNames, "exampleparent")
	tests := []struct {
		a, b string
		want bool
	}{
		{"Example", "example", true},
		{"Example", "Example Group B.V.", true},
		{"Example N.V.", "Example", true},
		{"Bits & Bytes", "bits bytes", true},
		{"de Voorbeeld", "voorbeeld", true},
		{"Example Group", "examplegroup", true},
		{"de Voorbeeld", "devoorbeeld", true},
		{"Example", "Examples", false}, // only whole words count
		{"Example One", "Example Two", false},
		{"Example Parent B.V.", "Example", true},
		{"Example Parent", "Other", false},
		{"", "Example", false},
	}
	for _, tt := range tests {
		if got := SameCompany(tt.a, tt.b); got != tt.want {
			t.Errorf("sameCompany(%q, %q) = %v, want %v", tt.a, tt.b, got, tt.want)
		}
	}
}
