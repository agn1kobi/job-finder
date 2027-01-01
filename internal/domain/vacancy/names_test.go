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
		{"Example", "Examples", false},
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

func TestIsAddressOf(t *testing.T) {
	tests := []struct {
		name, address, company string
		want                   bool
	}{
		{"in front of a job site", "https://example.recruitee.com/o/1", "Example B.V.", true},
		{"with bv behind it", "https://examplebv.recruitee.com/o/1", "Example B.V.", true},
		{"its own website", "https://jobs.example-labs.com/1", "Example Labs", true},
		{"behind a job site", "https://jobs.ashbyhq.com/example/1", "Example", true},
		{"only a part of the name", "https://examples.com/1", "Example", false},
		{"a short name", "https://abc.com/1", "ABC", false},
		{"no address", "", "Example", false},
		{"a broken address", "https://%zz", "Example", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsAddressOf(tt.address, tt.company); got != tt.want {
				t.Errorf("got %v", got)
			}
		})
	}
}

func TestTheSameRoleInAnotherOrder(t *testing.T) {
	if !SameRole("Software Engineer, Backend", "Backend Software Engineer") {
		t.Error("the words are the same")
	}
}
