package company

import "testing"

func TestCalled(t *testing.T) {
	for name, tt := range map[string]struct {
		name      string
		companies []Named
		want      string
	}{
		"without the legal form":         {"example", []Named{{ID: "1", Name: "Example B.V."}, {ID: "2", Name: "Example Bank N.V."}}, "1"},
		"without the article":            {"Voorbeeld", []Named{{ID: "1", Name: "De Voorbeeld B.V."}}, "1"},
		"written with other signs":       {"Bits and-Bytes", []Named{{ID: "1", Name: "Bits and Bytes"}}, "1"},
		"a longer name is not enough":    {"Example", []Named{{ID: "1", Name: "Example Bank N.V."}}, ""},
		"two fit":                        {"Example", []Named{{ID: "1", Name: "Example B.V."}, {ID: "2", Name: "Example N.V."}}, ""},
		"two fit, one was called this":   {"example", []Named{{ID: "1", Name: "Example B.V."}, {ID: "2", Name: "Example N.V.", OtherNames: []string{"Example"}}}, "2"},
		"two fit, applied at this one":   {"Example N.V.", []Named{{ID: "1", Name: "Example B.V.", Applied: true}, {ID: "2", Name: "Example N.V.", Applied: true}}, "2"},
		"two were called this":           {"Other", []Named{{ID: "1", Name: "A", OtherNames: []string{"Other"}}, {ID: "2", Name: "B", OtherNames: []string{"Other"}}}, ""},
		"another name":                   {"Other", []Named{{ID: "1", Name: "Example", OtherNames: []string{"Other"}}}, "1"},
		"a name with only signs is none": {"!", []Named{{ID: "1", Name: "?"}}, ""},
	} {
		t.Run(name, func(t *testing.T) {
			if got, found := Called(tt.name, tt.companies); got != tt.want || found != (tt.want != "") {
				t.Errorf("got %q and %v, want %q", got, found, tt.want)
			}
		})
	}
}
